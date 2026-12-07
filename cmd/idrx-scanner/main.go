package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	idrx "github.com/fiandev/idrx-sdk"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	evmAddr := strings.TrimSpace(os.Getenv("IDRX_DEPOSIT_ADDRESS"))
	solAddr := strings.TrimSpace(os.Getenv("IDRX_SOLANA_DEPOSIT_ADDRESS"))
	if evmAddr == "" && solAddr == "" {
		log.Error("IDRX_DEPOSIT_ADDRESS or IDRX_SOLANA_DEPOSIT_ADDRESS is required")
		os.Exit(1)
	}

	rpcURLs := map[string]string{
		idrx.ChainPolygon: strings.TrimSpace(os.Getenv("IDRX_RPC_POLYGON")),
		idrx.ChainBNB:     strings.TrimSpace(os.Getenv("IDRX_RPC_BNB")),
		idrx.ChainBase:    strings.TrimSpace(os.Getenv("IDRX_RPC_BASE")),
		idrx.ChainCelo:    strings.TrimSpace(os.Getenv("IDRX_RPC_CELO")),
		idrx.ChainMonad:   strings.TrimSpace(os.Getenv("IDRX_RPC_MONAD")),
		idrx.ChainKaia:    strings.TrimSpace(os.Getenv("IDRX_RPC_KAIA")),
		idrx.ChainSolana:  strings.TrimSpace(os.Getenv("IDRX_RPC_SOLANA")),
	}

	pollInterval := 10 * time.Second
	if v := strings.TrimSpace(os.Getenv("IDRX_POLL_INTERVAL")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			pollInterval = d
		}
	}

	scanner, err := idrx.NewScanner(idrx.ScannerConfig{
		DepositAddress:       evmAddr,
		SolanaDepositAddress: solAddr,
		RPCURLs:              rpcURLs,
		PollInterval:         pollInterval,
		Confirmations:        1,
		Logger:               log,
		OnTransfer: func(_ context.Context, ev idrx.TransferEvent) error {
			log.Info("incoming IDRX transfer",
				"chain", ev.ChainName,
				"chain_id", ev.ChainID,
				"tx_hash", ev.TxHash,
				"from", ev.From,
				"to", ev.To,
				"amount_idr", ev.AmountIDR,
				"block", ev.BlockNumber,
			)
			return nil
		},
	})
	if err != nil {
		log.Error("failed to initialize scanner", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Info("idrx-scanner started", "poll_interval", pollInterval)
	scanner.Start(ctx)
	log.Info("idrx-scanner stopped")
}
