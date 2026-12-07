package idrx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// erc20TransferTopic is the keccak256 hash of Transfer(address,address,uint256).
const erc20TransferTopic = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"

// TransferEvent represents a verified incoming IDRX token transfer.
type TransferEvent struct {
	ChainID         string
	ChainName       string
	ContractAddress string
	TxHash          string
	From            string
	To              string
	RawAmount       string
	AmountIDR       int64
	BlockNumber     uint64
	LogIndex        uint64
}

// ScannerConfig configures the multi-chain IDRX blockchain worker scanner.
type ScannerConfig struct {
	DepositAddress       string
	SolanaDepositAddress string
	RPCURLs              map[string]string
	PollInterval         time.Duration
	Confirmations        uint64
	HTTPClient           *http.Client
	OnTransfer           func(context.Context, TransferEvent) error
	Logger               *slog.Logger
}

// Scanner polls configured EVM and Solana RPC endpoints for incoming IDRX transfers.
type Scanner struct {
	cfg        ScannerConfig
	httpClient *http.Client
	log        *slog.Logger

	mu           sync.Mutex
	lastEVMBlock map[string]uint64
	lastSolSig   string
	seenSolSigs  map[string]struct{}
}

// NewScanner creates a new IDRX blockchain worker scanner.
func NewScanner(cfg ScannerConfig) (*Scanner, error) {
	if cfg.OnTransfer == nil {
		return nil, fmt.Errorf("idrx: scanner OnTransfer callback is required")
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 10 * time.Second
	}
	if cfg.Confirmations == 0 {
		cfg.Confirmations = 1
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	log := cfg.Logger
	if log == nil {
		log = slog.Default()
	}

	return &Scanner{
		cfg:          cfg,
		httpClient:   httpClient,
		log:          log,
		lastEVMBlock: make(map[string]uint64),
		seenSolSigs:  make(map[string]struct{}),
	}, nil
}

// Start runs the scanner polling loop until ctx is cancelled.
func (s *Scanner) Start(ctx context.Context) {
	ticker := time.NewTicker(s.cfg.PollInterval)
	defer ticker.Stop()

	if err := s.ScanOnce(ctx); err != nil && ctx.Err() == nil {
		s.log.Warn("idrx scanner initial scan failed", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.ScanOnce(ctx); err != nil && ctx.Err() == nil {
				s.log.Warn("idrx scanner poll failed", "error", err)
			}
		}
	}
}

// ScanOnce scans all configured chains once for new incoming IDRX transfers.
// If a chain has comma-separated RPC URLs, they are tried in order as fallbacks.
func (s *Scanner) ScanOnce(ctx context.Context) error {
	var errs []error
	for chainID, rawURLs := range s.cfg.RPCURLs {
		urls := splitRPCURLs(rawURLs)
		if len(urls) == 0 {
			continue
		}
		info, ok := SupportedChains[chainID]
		if !ok {
			continue
		}

		if chainID == ChainSolana {
			if strings.TrimSpace(s.cfg.SolanaDepositAddress) == "" {
				continue
			}
		} else {
			if strings.TrimSpace(s.cfg.DepositAddress) == "" {
				continue
			}
		}

		var chainErrs []error
		succeeded := false
		for _, rpcURL := range urls {
			var err error
			if chainID == ChainSolana {
				err = s.scanSolanaChain(ctx, info, rpcURL)
			} else {
				err = s.scanEVMChain(ctx, info, rpcURL)
			}
			if err == nil {
				succeeded = true
				break
			}
			chainErrs = append(chainErrs, err)
		}
		if !succeeded && len(chainErrs) > 0 {
			errs = append(errs, fmt.Errorf("chain %s (%s): %w", info.Name, chainID, errors.Join(chainErrs...)))
		}
	}
	return errors.Join(errs...)
}

func splitRPCURLs(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if u := strings.TrimSpace(p); u != "" {
			out = append(out, u)
		}
	}
	return out
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (s *Scanner) callRPC(ctx context.Context, rpcURL, method string, params any, out any) error {
	body, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rpcURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", DefaultUserAgent)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("rpc status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var rpcResp rpcResponse
	if err := json.Unmarshal(raw, &rpcResp); err != nil {
		return err
	}
	if rpcResp.Error != nil {
		return fmt.Errorf("rpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}
	if out != nil && len(rpcResp.Result) > 0 {
		return json.Unmarshal(rpcResp.Result, out)
	}
	return nil
}

type evmLog struct {
	Address     string   `json:"address"`
	Topics      []string `json:"topics"`
	Data        string   `json:"data"`
	BlockNumber string   `json:"blockNumber"`
	TxHash      string   `json:"transactionHash"`
	LogIndex    string   `json:"logIndex"`
}

func (s *Scanner) scanEVMChain(ctx context.Context, info ChainInfo, rpcURL string) error {
	var blockHex string
	if err := s.callRPC(ctx, rpcURL, "eth_blockNumber", []any{}, &blockHex); err != nil {
		return err
	}
	latestBlock, err := parseHexUint64(blockHex)
	if err != nil {
		return fmt.Errorf("invalid blockNumber %q: %w", blockHex, err)
	}
	if latestBlock < s.cfg.Confirmations {
		return nil
	}
	safeBlock := latestBlock - s.cfg.Confirmations

	s.mu.Lock()
	fromBlock, seen := s.lastEVMBlock[info.ChainID]
	s.mu.Unlock()

	if !seen {
		if safeBlock > 10 {
			fromBlock = safeBlock - 10
		} else {
			fromBlock = 0
		}
	} else if fromBlock >= safeBlock {
		return nil
	} else {
		fromBlock++
	}

	paddedTo := padEVMAddress(s.cfg.DepositAddress)
	filter := map[string]any{
		"fromBlock": fmt.Sprintf("0x%x", fromBlock),
		"toBlock":   fmt.Sprintf("0x%x", safeBlock),
		"address":   info.ContractAddress,
		"topics":    []any{erc20TransferTopic, nil, paddedTo},
	}

	var logs []evmLog
	if err := s.callRPC(ctx, rpcURL, "eth_getLogs", []any{filter}, &logs); err != nil {
		return err
	}

	for _, lg := range logs {
		rawVal, ok := new(big.Int).SetString(strings.TrimPrefix(lg.Data, "0x"), 16)
		if !ok {
			continue
		}
		amountIDR := normalizeToIDR(rawVal, info.Decimals)
		if amountIDR <= 0 {
			continue
		}
		fromAddr := ""
		if len(lg.Topics) > 1 {
			fromAddr = unpadEVMAddress(lg.Topics[1])
		}
		toAddr := s.cfg.DepositAddress
		if len(lg.Topics) > 2 {
			toAddr = unpadEVMAddress(lg.Topics[2])
		}
		blkNum, _ := parseHexUint64(lg.BlockNumber)
		logIdx, _ := parseHexUint64(lg.LogIndex)

		ev := TransferEvent{
			ChainID:         info.ChainID,
			ChainName:       info.Name,
			ContractAddress: info.ContractAddress,
			TxHash:          lg.TxHash,
			From:            fromAddr,
			To:              toAddr,
			RawAmount:       rawVal.String(),
			AmountIDR:       amountIDR,
			BlockNumber:     blkNum,
			LogIndex:        logIdx,
		}
		if err := s.cfg.OnTransfer(ctx, ev); err != nil {
			return err
		}
	}

	s.mu.Lock()
	s.lastEVMBlock[info.ChainID] = safeBlock
	s.mu.Unlock()
	return nil
}

type solanaSignatureInfo struct {
	Signature string `json:"signature"`
	Slot      uint64 `json:"slot"`
	Err       any    `json:"err"`
}

type solanaTokenBalance struct {
	AccountIndex  int    `json:"accountIndex"`
	Mint          string `json:"mint"`
	Owner         string `json:"owner"`
	UITokenAmount struct {
		Amount   string `json:"amount"`
		Decimals int    `json:"decimals"`
	} `json:"uiTokenAmount"`
}

type solanaTransactionResult struct {
	Slot uint64 `json:"slot"`
	Meta *struct {
		Err               any                  `json:"err"`
		PreTokenBalances  []solanaTokenBalance `json:"preTokenBalances"`
		PostTokenBalances []solanaTokenBalance `json:"postTokenBalances"`
	} `json:"meta"`
}

func (s *Scanner) scanSolanaChain(ctx context.Context, info ChainInfo, rpcURL string) error {
	var sigs []solanaSignatureInfo
	params := []any{
		s.cfg.SolanaDepositAddress,
		map[string]any{"limit": 20},
	}
	if err := s.callRPC(ctx, rpcURL, "getSignaturesForAddress", params, &sigs); err != nil {
		return err
	}

	for _, sig := range sigs {
		if sig.Err != nil {
			continue
		}
		s.mu.Lock()
		_, alreadySeen := s.seenSolSigs[sig.Signature]
		s.mu.Unlock()
		if alreadySeen {
			continue
		}

		var tx solanaTransactionResult
		txParams := []any{
			sig.Signature,
			map[string]any{
				"encoding":                       "jsonParsed",
				"maxSupportedTransactionVersion": 0,
			},
		}
		if err := s.callRPC(ctx, rpcURL, "getTransaction", txParams, &tx); err != nil {
			return err
		}
		if tx.Meta != nil && tx.Meta.Err == nil {
			pre := make(map[int]*big.Int)
			for _, b := range tx.Meta.PreTokenBalances {
				if b.Mint == info.ContractAddress && b.Owner == s.cfg.SolanaDepositAddress {
					if v, ok := new(big.Int).SetString(b.UITokenAmount.Amount, 10); ok {
						pre[b.AccountIndex] = v
					}
				}
			}
			for _, b := range tx.Meta.PostTokenBalances {
				if b.Mint != info.ContractAddress || b.Owner != s.cfg.SolanaDepositAddress {
					continue
				}
				postVal, ok := new(big.Int).SetString(b.UITokenAmount.Amount, 10)
				if !ok {
					continue
				}
				preVal := pre[b.AccountIndex]
				if preVal == nil {
					preVal = big.NewInt(0)
				}
				delta := new(big.Int).Sub(postVal, preVal)
				if delta.Sign() <= 0 {
					continue
				}
				amountIDR := normalizeToIDR(delta, info.Decimals)
				if amountIDR <= 0 {
					continue
				}
				ev := TransferEvent{
					ChainID:         info.ChainID,
					ChainName:       info.Name,
					ContractAddress: info.ContractAddress,
					TxHash:          sig.Signature,
					To:              s.cfg.SolanaDepositAddress,
					RawAmount:       delta.String(),
					AmountIDR:       amountIDR,
					BlockNumber:     tx.Slot,
				}
				if err := s.cfg.OnTransfer(ctx, ev); err != nil {
					return err
				}
			}
		}

		s.mu.Lock()
		s.seenSolSigs[sig.Signature] = struct{}{}
		s.mu.Unlock()
	}
	return nil
}

// normalizeToIDR converts a raw token amount to whole IDR (1 IDRX = 1 IDR).
func normalizeToIDR(raw *big.Int, decimals int) int64 {
	if raw == nil || raw.Sign() <= 0 {
		return 0
	}
	if decimals <= 0 {
		return raw.Int64()
	}
	divisor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	whole := new(big.Int).Div(raw, divisor)
	return whole.Int64()
}

func parseHexUint64(s string) (uint64, error) {
	trimmed := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "0x")
	if trimmed == "" {
		return 0, nil
	}
	return strconv.ParseUint(trimmed, 16, 64)
}

func padEVMAddress(addr string) string {
	clean := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(addr)), "0x")
	return "0x" + strings.Repeat("0", 64-len(clean)) + clean
}

func unpadEVMAddress(topic string) string {
	clean := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(topic)), "0x")
	if len(clean) >= 40 {
		return "0x" + clean[len(clean)-40:]
	}
	return "0x" + clean
}
