package idrx

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestScanner_EVMTransfer_Decimals0And2(t *testing.T) {
	var mu sync.Mutex
	var events []TransferEvent

	evmServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req rpcRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode rpc request: %v", err)
		}
		switch req.Method {
		case "eth_blockNumber":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result":  "0x64", // 100
			})
		case "eth_getLogs":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": []evmLog{
					{
						Address:         SupportedChains[ChainBase].ContractAddress,
						Topics:          []string{erc20TransferTopic, padEVMAddress("0x1111111111111111111111111111111111111111"), padEVMAddress("0x2222222222222222222222222222222222222222")},
						Data:            "0x0f4240", // 1,000,000 -> 10,000 IDRX (decimals=2)
						BlockNumber: "0x63",
						TxHash:      "0xabc123",
						LogIndex:    "0x0",
					},
				},
			})
		default:
			t.Fatalf("unexpected method: %s", req.Method)
		}
	}))
	defer evmServer.Close()

	scanner, err := NewScanner(ScannerConfig{
		DepositAddress: "0x2222222222222222222222222222222222222222",
		RPCURLs: map[string]string{
			ChainBase: evmServer.URL,
		},
		Confirmations: 1,
		OnTransfer: func(_ context.Context, ev TransferEvent) error {
			mu.Lock()
			events = append(events, ev)
			mu.Unlock()
			return nil
		},
	})
	if err != nil {
		t.Fatalf("NewScanner: %v", err)
	}

	if err := scanner.ScanOnce(context.Background()); err != nil {
		t.Fatalf("ScanOnce: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].AmountIDR != 10000 {
		t.Fatalf("expected AmountIDR 10000, got %d", events[0].AmountIDR)
	}
	if events[0].TxHash != "0xabc123" {
		t.Fatalf("expected txHash 0xabc123, got %s", events[0].TxHash)
	}
}

func TestScanner_RPCFallbackAndUserAgent(t *testing.T) {
	var seenUA string
	badServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"API key disabled"}`, http.StatusUnauthorized)
	}))
	defer badServer.Close()

	goodServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenUA = r.Header.Get("User-Agent")
		var req rpcRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req.Method {
		case "eth_blockNumber":
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": "0x20"})
		case "eth_getLogs":
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": []evmLog{}})
		}
	}))
	defer goodServer.Close()

	scanner, err := NewScanner(ScannerConfig{
		DepositAddress: "0x2222222222222222222222222222222222222222",
		RPCURLs: map[string]string{
			ChainPolygon: badServer.URL + "," + goodServer.URL,
		},
		OnTransfer: func(_ context.Context, _ TransferEvent) error { return nil },
	})
	if err != nil {
		t.Fatalf("NewScanner: %v", err)
	}
	if err := scanner.ScanOnce(context.Background()); err != nil {
		t.Fatalf("expected fallback RPC to succeed, got: %v", err)
	}
	if seenUA != DefaultUserAgent {
		t.Fatalf("expected User-Agent %q, got %q", DefaultUserAgent, seenUA)
	}
}
