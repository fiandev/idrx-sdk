package idrx

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

// CreateMintRequest creates a Flow A (hosted checkout) or Flow B (direct VA) mint order via POST /transaction/mint-request.
func (c *Client) CreateMintRequest(ctx context.Context, req MintRequest) (*MintResponse, error) {
	if err := ValidateMintAmount(req.NetworkChainID, req.ToBeMinted); err != nil {
		return nil, err
	}
	if req.DestinationWalletAddress == "" {
		return nil, errors.New("idrx: destinationWalletAddress is required")
	}
	if req.NetworkChainID == "" {
		return nil, errors.New("idrx: networkChainId is required")
	}
	if req.RequestType == "" {
		req.RequestType = "idrx"
	}

	var resp Response[MintResponse]
	if err := c.doJSON(ctx, http.MethodPost, "/transaction/mint-request", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetPaymentPayload retrieves the cached payment payload for an existing Flow B mint order
// via GET /duitku-snap/checkout/payment-payload.
func (c *Client) GetPaymentPayload(ctx context.Context, merchantOrderID string) (*PaymentPayloadResponse, error) {
	if merchantOrderID == "" {
		return nil, errors.New("idrx: merchantOrderId is required")
	}

	query := url.Values{}
	query.Set("merchantOrderId", merchantOrderID)

	var resp Response[PaymentPayloadResponse]
	if err := c.doJSON(ctx, http.MethodGet, "/duitku-snap/checkout/payment-payload", query, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// CreateRedeemRequest submits an on-chain burn for fiat IDR payout via POST /transaction/redeem-request.
// Retrying with the same txHash is idempotent and returns AlreadyExists=true with RedeemRequestID set.
func (c *Client) CreateRedeemRequest(ctx context.Context, req RedeemRequest) (*RedeemResponse, error) {
	if req.TxHash == "" {
		return nil, errors.New("idrx: txHash is required")
	}
	if req.NetworkChainID == "" {
		return nil, errors.New("idrx: networkChainId is required")
	}
	if req.AmountTransfer == "" {
		return nil, errors.New("idrx: amountTransfer is required")
	}
	if req.BankAccount == "" || req.BankCode == "" {
		return nil, errors.New("idrx: bankAccount and bankCode are required")
	}

	var resp Response[RedeemResponse]
	if err := c.doJSON(ctx, http.MethodPost, "/transaction/redeem-request", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// CreateBridgeRequest submits a cross-chain IDRX bridge request via POST /transaction/bridge-request.
func (c *Client) CreateBridgeRequest(ctx context.Context, req BridgeRequest) (*BridgeResponse, error) {
	if req.TxHashBurn == "" {
		return nil, errors.New("idrx: txHashBurn is required")
	}
	if req.BridgeFromChainID <= 0 || req.BridgeToChainID <= 0 {
		return nil, errors.New("idrx: bridgeFromChainId and bridgeToChainId must be positive")
	}
	if req.Amount == "" {
		return nil, errors.New("idrx: amount is required")
	}
	if req.BridgeNonce == "" {
		return nil, errors.New("idrx: bridgeNonce is required")
	}
	if req.DestinationWalletAddress == "" {
		return nil, errors.New("idrx: destinationWalletAddress is required")
	}

	var resp Response[BridgeResponse]
	if err := c.doJSON(ctx, http.MethodPost, "/transaction/bridge-request", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListMethods returns supported banks, bank codes, and single-transfer limits via GET /transaction/method.
func (c *Client) ListMethods(ctx context.Context) ([]BankMethod, error) {
	var resp Response[[]BankMethod]
	if err := c.doJSON(ctx, http.MethodGet, "/transaction/method", nil, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetMintHistory queries MINT transaction history via GET /transaction/user-transaction-history.
func (c *Client) GetMintHistory(ctx context.Context, params TransactionHistoryParams) (*TransactionHistoryResponse[MintRecord], error) {
	params.TransactionType = TransactionTypeMint
	return getTransactionHistory[MintRecord](ctx, c, params)
}

// GetBurnHistory queries BURN (redeem) transaction history via GET /transaction/user-transaction-history.
func (c *Client) GetBurnHistory(ctx context.Context, params TransactionHistoryParams) (*TransactionHistoryResponse[BurnRecord], error) {
	params.TransactionType = TransactionTypeBurn
	return getTransactionHistory[BurnRecord](ctx, c, params)
}

// GetBridgeHistory queries BRIDGE transaction history via GET /transaction/user-transaction-history.
func (c *Client) GetBridgeHistory(ctx context.Context, params TransactionHistoryParams) (*TransactionHistoryResponse[BridgeRecord], error) {
	params.TransactionType = TransactionTypeBridge
	return getTransactionHistory[BridgeRecord](ctx, c, params)
}

// GetTransactionHistoryRaw queries transaction history with raw JSON records via GET /transaction/user-transaction-history.
func (c *Client) GetTransactionHistoryRaw(ctx context.Context, params TransactionHistoryParams) (*TransactionHistoryResponse[json.RawMessage], error) {
	return getTransactionHistory[json.RawMessage](ctx, c, params)
}

func getTransactionHistory[T any](ctx context.Context, c *Client, params TransactionHistoryParams) (*TransactionHistoryResponse[T], error) {
	if params.TransactionType == "" {
		return nil, errors.New("idrx: transactionType is required")
	}
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.Take <= 0 {
		params.Take = 10
	}

	q := url.Values{}
	q.Set("transactionType", string(params.TransactionType))
	q.Set("page", strconv.Itoa(params.Page))
	q.Set("take", strconv.Itoa(params.Take))

	if params.UserMintStatus != "" {
		q.Set("userMintStatus", string(params.UserMintStatus))
	}
	if params.PaymentStatus != "" {
		q.Set("paymentStatus", string(params.PaymentStatus))
	}
	if params.BurnStatus != "" {
		q.Set("burnStatus", string(params.BurnStatus))
	}
	if params.BridgeStatus != "" {
		q.Set("bridgeStatus", string(params.BridgeStatus))
	}
	if params.MerchantOrderID != "" {
		q.Set("merchantOrderId", params.MerchantOrderID)
	}
	if params.OriginChainID != nil {
		q.Set("originChainId", strconv.FormatInt(*params.OriginChainID, 10))
	}
	if params.DestinationChainID != nil {
		q.Set("destinationChainId", strconv.FormatInt(*params.DestinationChainID, 10))
	}
	if params.AmountMax != "" {
		q.Set("amountMax", params.AmountMax)
	}
	if params.AmountMin != "" {
		q.Set("amountMin", params.AmountMin)
	}
	if params.TxHash != "" {
		q.Set("txHash", params.TxHash)
	}
	if params.OrderByDate != "" {
		q.Set("orderByDate", string(params.OrderByDate))
	}
	if params.OrderByAmount != "" {
		q.Set("orderByAmount", string(params.OrderByAmount))
	}

	var resp TransactionHistoryResponse[T]
	if err := c.doJSON(ctx, http.MethodGet, "/transaction/user-transaction-history", q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAdditionalFees retrieves tiered transaction fees via GET /transaction/get-additional-fees.
func (c *Client) GetAdditionalFees(ctx context.Context, params AdditionalFeesParams) ([]AdditionalFee, error) {
	if params.FeeType == "" {
		return nil, errors.New("idrx: feeType is required")
	}

	q := url.Values{}
	q.Set("feeType", string(params.FeeType))
	if params.ChainID != "" {
		q.Set("chainId", params.ChainID)
	}
	if params.Payment != "" {
		q.Set("payment", params.Payment)
	}
	if params.BankCode != "" {
		q.Set("bankCode", params.BankCode)
	}

	var resp Response[[]AdditionalFee]
	if err := c.doJSON(ctx, http.MethodGet, "/transaction/get-additional-fees", q, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
