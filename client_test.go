package idrx

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testSecretKey() string {
	return base64.StdEncoding.EncodeToString([]byte("super-secret-key"))
}

func TestCreateSignature(t *testing.T) {
	secret := testSecretKey()
	ts := "1700000000000"
	method := "POST"
	fullURL := "https://api.idrx.co/transaction/mint-request"
	body := []byte(`{"toBeMinted":"20000"}`)

	got, err := CreateSignature(method, fullURL, body, ts, secret)
	if err != nil {
		t.Fatalf("CreateSignature returned error: %v", err)
	}

	mac := hmac.New(sha256.New, []byte("super-secret-key"))
	mac.Write([]byte(ts))
	mac.Write([]byte(method))
	mac.Write([]byte(fullURL))
	mac.Write(body)
	want := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	if got != want {
		t.Fatalf("signature mismatch: got %q, want %q", got, want)
	}
}

func TestValidateMintAmount(t *testing.T) {
	tests := []struct {
		name    string
		chainID string
		amount  string
		wantErr bool
	}{
		{"polygon whole", ChainPolygon, "20000", false},
		{"polygon trailing zero", ChainPolygon, "20000.00", false},
		{"polygon fractional rejected", ChainPolygon, "20000.50", true},
		{"bnb fractional rejected", ChainBNB, "556931.42", true},
		{"base two decimals", ChainBase, "20000.42", false},
		{"base three decimals rejected", ChainBase, "20000.123", true},
		{"below min rejected", ChainBase, "19999", true},
		{"above max rejected", ChainBase, "1000000001", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateMintAmount(tc.chainID, tc.amount)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateMintAmount(%q, %q) err=%v, wantErr=%v", tc.chainID, tc.amount, err, tc.wantErr)
			}
		})
	}
}

func TestClientMintAndAuthHeaders(t *testing.T) {
	fixedTime := time.UnixMilli(1700000000000)
	secret := testSecretKey()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/transaction/mint-request" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("idrx-api-key"); got != "test-key" {
			t.Fatalf("unexpected api key header: %q", got)
		}
		if got := r.Header.Get("idrx-api-ts"); got != "1700000000000" {
			t.Fatalf("unexpected ts header: %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != DefaultUserAgent {
			t.Fatalf("unexpected User-Agent: %q", got)
		}
		if got := r.Header.Get("idrx-api-sig"); got == "" {
			t.Fatal("missing idrx-api-sig header")
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"statusCode": 200,
			"message": "success",
			"data": {
				"id": 1234,
				"merchantOrderId": "20260728130000",
				"reference": "SNAP-20260728130000",
				"checkoutUrl": "https://checkout.idrx.co?token=abc",
				"paymentUrl": "https://checkout.idrx.co?token=abc"
			}
		}`))
	}))
	defer srv.Close()

	client, err := NewClient("test-key", secret,
		WithBaseURL(srv.URL),
		WithClock(func() time.Time { return fixedTime }),
	)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	resp, err := client.CreateMintRequest(context.Background(), MintRequest{
		ToBeMinted:               "20000",
		DestinationWalletAddress: "0x7D1398C397C64368B7079bD5b3EE904aaaf8A495",
		NetworkChainID:           ChainBase,
		ReturnURL:                "https://example.com/cb",
	})
	if err != nil {
		t.Fatalf("CreateMintRequest failed: %v", err)
	}
	if resp.MerchantOrderID != "20260728130000" {
		t.Fatalf("unexpected merchantOrderId: %q", resp.MerchantOrderID)
	}
}

func TestOnboardingMultipartAndBankAccounts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/auth/onboarding":
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data;") {
				t.Fatalf("expected multipart content-type, got %q", r.Header.Get("Content-Type"))
			}
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Fatalf("ParseMultipartForm: %v", err)
			}
			if r.FormValue("email") != "john@example.com" {
				t.Fatalf("unexpected email: %q", r.FormValue("email"))
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"statusCode":201,"message":"success","data":{"id":1011,"fullname":"JOHN SMITH","createdAt":"2023-12-12T08:10:29.077Z","apiKey":"k","apiSecret":"s"}}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/auth/delete-bank-account/108":
			if r.URL.Query().Get("memberId") != "1011" {
				t.Fatalf("expected memberId=1011, got %q", r.URL.Query().Get("memberId"))
			}
			_, _ = w.Write([]byte(`{"statusCode":200,"message":"deleted","data":null}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := NewClient("test-key", testSecretKey(), WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	onboarded, err := client.Onboard(context.Background(), OnboardingRequest{
		Email:      "john@example.com",
		Fullname:   "JOHN SMITH",
		Address:    "Jakarta",
		IDNumber:   "123456",
		IDFileName: "ktp.png",
		IDFile:     bytes.NewBufferString("fake-png-bytes"),
	})
	if err != nil {
		t.Fatalf("Onboard: %v", err)
	}
	if onboarded.ID != 1011 {
		t.Fatalf("unexpected onboarded id: %d", onboarded.ID)
	}

	memberID := int64(1011)
	if err := client.DeleteBankAccount(context.Background(), 108, &memberID); err != nil {
		t.Fatalf("DeleteBankAccount: %v", err)
	}
}

func TestRedeemReplayAndAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/transaction/redeem-request":
			_, _ = w.Write([]byte(`{"statusCode":200,"message":"success","data":{"alreadyExists":true,"redeemRequestId":14}}`))
		case "/transaction/method":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"statusCode":401,"message":"User is not verified"}`))
		}
	}))
	defer srv.Close()

	client, err := NewClient("test-key", testSecretKey(), WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	redeemResp, err := client.CreateRedeemRequest(context.Background(), RedeemRequest{
		TxHash:          "0xabc",
		NetworkChainID:  ChainPolygon,
		AmountTransfer:  "25000",
		BankAccount:     "123456",
		BankCode:        "014",
		BankName:        "BANK CENTRAL ASIA",
		BankAccountName: "JOHN SMITH",
		WalletAddress:   "0x123",
	})
	if err != nil {
		t.Fatalf("CreateRedeemRequest: %v", err)
	}
	if !redeemResp.AlreadyExists || redeemResp.RedeemRequestID != 14 {
		t.Fatalf("expected replay response, got %+v", redeemResp)
	}

	_, err = client.ListMethods(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !apiErr.IsUnauthorized() {
		t.Fatalf("expected 401 APIError, got %v", err)
	}
}

func TestTransactionHistoryAndCallbacks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/transaction/user-transaction-history" {
			if r.URL.Query().Get("transactionType") != "MINT" {
				t.Fatalf("expected transactionType=MINT, got %q", r.URL.Query().Get("transactionType"))
			}
			_, _ = w.Write([]byte(`{
				"statusCode": 200,
				"message": "success",
				"metadata": {"page": 1, "perPage": 10, "pageCount": 1, "totalCount": 1},
				"records": [{"id": 311, "merchantOrderId": "20231219101707", "paymentStatus": "PAID", "userMintStatus": "MINTED", "toBeMinted": "19860", "paymentAmount": 20000}]
			}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	client, err := NewClient("test-key", testSecretKey(), WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	hist, err := client.GetMintHistory(context.Background(), TransactionHistoryParams{
		MerchantOrderID: "20231219101707",
		Page:            1,
		Take:            1,
	})
	if err != nil {
		t.Fatalf("GetMintHistory: %v", err)
	}
	if len(hist.Records) != 1 || !hist.Records[0].UserMintStatus.IsTerminal() {
		t.Fatalf("unexpected history records: %+v", hist.Records)
	}

	mintCB, err := ParseMintCallback(strings.NewReader(`{
		"id": 33687,
		"paymentAmount": 100000,
		"toBeMinted": "99391",
		"merchantOrderId": "20260509093000",
		"paymentStatus": "PAID",
		"userMintStatus": "MINTED",
		"MintRequestTransactionFees": [{"name": "Payment Method Fee", "amount": "609"}]
	}`))
	if err != nil {
		t.Fatalf("ParseMintCallback: %v", err)
	}
	fee, err := mintCB.IDRXFee()
	if err != nil || fee != 609 {
		t.Fatalf("expected IDRXFee 609, got %v (err=%v)", fee, err)
	}

	redeemCB, err := ParseRedeemCallback(strings.NewReader(`{
		"id": 1234,
		"burnStatus": "REFUNDED",
		"refund": {"txHash": "0x7d2e", "chainId": 8453, "toAddress": "0x8BD5", "amount": "50000", "createdAt": "2026-11-13T05:40:11.120Z"}
	}`))
	if err != nil {
		t.Fatalf("ParseRedeemCallback: %v", err)
	}
	if !redeemCB.BurnStatus.IsTerminal() || redeemCB.Refund == nil || redeemCB.Refund.TxHash != "0x7d2e" {
		t.Fatalf("unexpected redeem callback: %+v", redeemCB)
	}
	_ = json.RawMessage{}
}
