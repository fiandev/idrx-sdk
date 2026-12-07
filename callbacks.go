package idrx

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
)

// CallbackTransactionHistory is the payment gateway sub-object on MintCallbackPayload.
type CallbackTransactionHistory struct {
	ID               int64   `json:"id"`
	MerchantCode     string  `json:"merchantCode"`
	Amount           string  `json:"amount"`
	MerchantOrderID  string  `json:"merchantOrderId"`
	ProductDetail    string  `json:"productDetail"`
	AdditionalParam  string  `json:"additionalParam"`
	ResultCode       string  `json:"resultCode"`
	Signature        string  `json:"signature"`
	PaymentCode      string  `json:"paymentCode"`
	MerchantUserID   int64   `json:"merchantUserId"`
	Reference        string  `json:"reference"`
	SPUserHash       *string `json:"spUserHash"`
	IssuerCode       *string `json:"issuerCode"`
	SettlementDate   string  `json:"settlementDate"`
	PublisherOrderID string  `json:"publisherOrderId"`
	SourceAccount    string  `json:"sourceAccount"`
	Deleted          bool    `json:"deleted"`
	CreatedAt        string  `json:"createdAt"`
	UpdatedAt        string  `json:"updatedAt"`
}

// MintCallbackPayload represents the webhook JSON sent by IDRX when a mint reaches a terminal state.
// Note: IDRX callbacks are unsigned and not retried; always re-verify via GetMintHistory before crediting users.
type MintCallbackPayload struct {
	ID                         int64                       `json:"id"`
	PaymentAmount              float64                     `json:"paymentAmount"`
	ToBeMinted                 string                      `json:"toBeMinted"`
	MerchantOrderID            string                      `json:"merchantOrderId"`
	DestinationWalletAddress   string                      `json:"destinationWalletAddress"`
	ChainID                    int64                       `json:"chainId"`
	PaymentStatus              PaymentStatus               `json:"paymentStatus"`
	UserMintStatus             UserMintStatus              `json:"userMintStatus"`
	AdminMintStatus            string                      `json:"adminMintStatus"`
	TxHash                     string                      `json:"txHash"`
	Reference                  string                      `json:"reference"`
	RequestType                *string                     `json:"requestType"`
	CustomerVAName             string                      `json:"customerVaName"`
	PaymentProviderID          *int64                      `json:"paymentProviderId"`
	ReturnURL                  *string                     `json:"returnUrl"`
	ExpiryTimestamp            string                      `json:"expiryTimestamp"`
	IsApproved                 bool                        `json:"isApproved"`
	ReportStatus               string                      `json:"reportStatus"`
	ProcessByUserID            *int64                      `json:"processByUserId"`
	QredoTxID                  *string                     `json:"qredoTxId"`
	SignedTx                   *string                     `json:"signedTx"`
	Deleted                    bool                        `json:"deleted"`
	CreatedAt                  string                      `json:"createdAt"`
	UpdatedAt                  string                      `json:"updatedAt"`
	TransactionHistory         *CallbackTransactionHistory `json:"TransactionHistory,omitempty"`
	MintRequestTransactionFees []FeeItem                   `json:"MintRequestTransactionFees"`
}

// IDRXFee returns the effective IDRX-layer fee deducted from paymentAmount (`paymentAmount - toBeMinted`).
func (p *MintCallbackPayload) IDRXFee() (float64, error) {
	minted, err := strconv.ParseFloat(p.ToBeMinted, 64)
	if err != nil {
		return 0, fmt.Errorf("idrx: parse toBeMinted %q: %w", p.ToBeMinted, err)
	}
	return p.PaymentAmount - minted, nil
}

// RedeemCallbackFee represents a fee item on RedeemCallbackPayload.
type RedeemCallbackFee struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Amount          string `json:"amount"`
	RedeemRequestID int64  `json:"redeemRequestId"`
	Deleted         bool   `json:"deleted"`
}

// RedeemRefund describes the IDRX mint that returned funds on a REFUNDED redeem callback.
type RedeemRefund struct {
	TxHash    string `json:"txHash"`
	ChainID   int64  `json:"chainId"`
	ToAddress string `json:"toAddress"`
	Amount    string `json:"amount"`
	CreatedAt string `json:"createdAt"`
}

// RedeemCallbackPayload represents the webhook JSON sent by IDRX when a redeem reaches SUCCESS, FAILED, or REFUNDED.
type RedeemCallbackPayload struct {
	ID                           int64               `json:"id"`
	ChainID                      int64               `json:"chainId"`
	UserID                       int64               `json:"userId"`
	Requester                    string              `json:"requester"`
	TxHash                       string              `json:"txHash"`
	FromAddress                  string              `json:"fromAddress"`
	Amount                       string              `json:"amount"`
	BankName                     string              `json:"bankName"`
	BankCode                     string              `json:"bankCode"`
	BankAccountNumber            string              `json:"bankAccountNumber"`
	BankAccountName              string              `json:"bankAccountName"`
	BankAccountNumberHash        *string             `json:"bankAccountNumberHash"`
	CustRefNumber                string              `json:"custRefNumber"`
	DisburseID                   *int64              `json:"disburseId"`
	BurnStatus                   BurnStatus          `json:"burnStatus"`
	CreatedAt                    string              `json:"createdAt"`
	UpdatedAt                    string              `json:"updatedAt"`
	Deleted                      bool                `json:"deleted"`
	ReportStatus                 string              `json:"reportStatus"`
	Notes                        *string             `json:"notes"`
	RedeemRequestTransactionFees []RedeemCallbackFee `json:"RedeemRequestTransactionFees"`
	Refund                       *RedeemRefund       `json:"refund,omitempty"`
}

// ParseMintCallback decodes a mint callback JSON payload from r.
func ParseMintCallback(r io.Reader) (*MintCallbackPayload, error) {
	var payload MintCallbackPayload
	if err := json.NewDecoder(r).Decode(&payload); err != nil {
		return nil, fmt.Errorf("idrx: decode mint callback: %w", err)
	}
	return &payload, nil
}

// ParseRedeemCallback decodes a redeem callback JSON payload from r.
func ParseRedeemCallback(r io.Reader) (*RedeemCallbackPayload, error) {
	var payload RedeemCallbackPayload
	if err := json.NewDecoder(r).Decode(&payload); err != nil {
		return nil, fmt.Errorf("idrx: decode redeem callback: %w", err)
	}
	return &payload, nil
}
