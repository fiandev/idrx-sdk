package idrx

import "io"

// TransactionType selects the category in transaction history queries.
type TransactionType string

const (
	TransactionTypeMint   TransactionType = "MINT"
	TransactionTypeBurn   TransactionType = "BURN"
	TransactionTypeBridge TransactionType = "BRIDGE"
	TransactionTypeSend   TransactionType = "SEND"
)

// PaymentStatus tracks the fiat payment state of a mint order.
type PaymentStatus string

const (
	PaymentStatusWaitingForPayment PaymentStatus = "WAITING_FOR_PAYMENT"
	PaymentStatusPaid              PaymentStatus = "PAID"
	PaymentStatusExpired           PaymentStatus = "EXPIRED"
)

// IsTerminal reports whether the payment status is final.
func (s PaymentStatus) IsTerminal() bool {
	return s == PaymentStatusPaid || s == PaymentStatusExpired
}

// UserMintStatus tracks the on-chain token delivery state of a mint order.
type UserMintStatus string

const (
	UserMintStatusNotAvailable UserMintStatus = "NOT_AVAILABLE"
	UserMintStatusProcessing   UserMintStatus = "PROCESSING"
	UserMintStatusMinted       UserMintStatus = "MINTED"
	UserMintStatusRejected     UserMintStatus = "REJECTED"
	UserMintStatusRefund       UserMintStatus = "REFUND"
)

// IsTerminal reports whether the mint status is final.
func (s UserMintStatus) IsTerminal() bool {
	return s == UserMintStatusMinted || s == UserMintStatusRejected || s == UserMintStatusRefund
}

// BurnStatus tracks the status of a redeem (burn) request.
type BurnStatus string

const (
	BurnStatusPending        BurnStatus = "PENDING"
	BurnStatusRequested      BurnStatus = "REQUESTED"
	BurnStatusInProcess      BurnStatus = "IN_PROCESS"
	BurnStatusActionRequired BurnStatus = "ACTION_REQUIRED"
	BurnStatusSuccess        BurnStatus = "SUCCESS"
	BurnStatusFailed         BurnStatus = "FAILED"
	BurnStatusInvalid        BurnStatus = "INVALID"
	BurnStatusRejected       BurnStatus = "REJECTED"
	BurnStatusRefunded       BurnStatus = "REFUNDED"
)

// IsTerminal reports whether the burn status is final.
// Note: PENDING, REQUESTED, IN_PROCESS, and ACTION_REQUIRED are non-terminal.
func (s BurnStatus) IsTerminal() bool {
	switch s {
	case BurnStatusSuccess, BurnStatusFailed, BurnStatusInvalid, BurnStatusRejected, BurnStatusRefunded:
		return true
	default:
		return false
	}
}

// BridgeStatus tracks the status of a cross-chain bridge request.
type BridgeStatus string

const (
	BridgeStatusPending    BridgeStatus = "PENDING"
	BridgeStatusRequested  BridgeStatus = "REQUESTED"
	BridgeStatusProcessing BridgeStatus = "PROCESSING"
	BridgeStatusApproved   BridgeStatus = "APPROVED"
	BridgeStatusSuccess    BridgeStatus = "SUCCESS"
	BridgeStatusFailed     BridgeStatus = "FAILED"
	BridgeStatusRejected   BridgeStatus = "REJECTED"
	BridgeStatusExpired    BridgeStatus = "EXPIRED"
)

// IsTerminal reports whether the bridge status is final.
func (s BridgeStatus) IsTerminal() bool {
	switch s {
	case BridgeStatusSuccess, BridgeStatusFailed, BridgeStatusRejected, BridgeStatusExpired:
		return true
	default:
		return false
	}
}

// FeeType identifies the transaction category for GetAdditionalFees.
type FeeType string

const (
	FeeTypeMint   FeeType = "MINT"
	FeeTypeRedeem FeeType = "REDEEM"
	FeeTypeRefund FeeType = "REFUND"
	FeeTypeBridge FeeType = "BRIDGE"
)

// SortOrder specifies ascending or descending ordering.
type SortOrder string

const (
	SortOrderAsc  SortOrder = "ASC"
	SortOrderDesc SortOrder = "DESC"
)

// --- Onboarding API Types ---

// OnboardingRequest is the multipart payload for POST /auth/onboarding.
type OnboardingRequest struct {
	Email      string
	Fullname   string
	Address    string
	IDNumber   string
	IDFileName string
	IDFile     io.Reader
}

// OnboardingResponse is returned by POST /auth/onboarding.
type OnboardingResponse struct {
	ID        int64  `json:"id"`
	Fullname  string `json:"fullname"`
	CreatedAt string `json:"createdAt"`
	APIKey    string `json:"apiKey"`
	APISecret string `json:"apiSecret"`
}

// MemberAPIKey represents an API key entry on a Member.
type MemberAPIKey struct {
	APIKey string `json:"apiKey"`
}

// Member represents an organization user returned by GET /auth/members.
type Member struct {
	ID        int64          `json:"id"`
	Email     string         `json:"email"`
	CreatedAt string         `json:"createdAt"`
	Fullname  string         `json:"fullname"`
	APIKeys   []MemberAPIKey `json:"ApiKeys"`
}

// AddBankAccountRequest is the JSON payload for POST /auth/add-bank-account.
type AddBankAccountRequest struct {
	BankAccountNumber string `json:"bankAccountNumber"`
	BankCode          string `json:"bankCode"`
	BankName          string `json:"bankName"`
	Notes             string `json:"notes,omitempty"`
	MemberID          *int64 `json:"memberId,omitempty"`
}

// DepositWalletAddress holds the deposit address associated with a bank account.
type DepositWalletAddress struct {
	WalletAddress string `json:"walletAddress"`
	CreatedAt     string `json:"createdAt"`
}

// BankAccount represents a registered bank account returned by onboarding bank endpoints.
type BankAccount struct {
	ID                    int64                 `json:"id"`
	UserID                int64                 `json:"userId"`
	BankAccountNumber     string                `json:"bankAccountNumber"`
	BankAccountName       string                `json:"bankAccountName"`
	BankAccountNumberHash *string               `json:"bankAccountNumberHash"`
	BankCode              string                `json:"bankCode"`
	BankName              string                `json:"bankName"`
	Deleted               bool                  `json:"deleted"`
	DepositWalletAddress  *DepositWalletAddress `json:"DepositWalletAddress,omitempty"`
}

// --- Transaction API Types ---

// MintRequest is the JSON payload for POST /transaction/mint-request.
type MintRequest struct {
	ToBeMinted               string `json:"toBeMinted"`
	DestinationWalletAddress string `json:"destinationWalletAddress"`
	NetworkChainID           string `json:"networkChainId"`
	ReturnURL                string `json:"returnUrl,omitempty"`
	RequestType              string `json:"requestType,omitempty"`
	ExpiryPeriod             *int   `json:"expiryPeriod,omitempty"`
	ProductDetails           string `json:"productDetails,omitempty"`
	PaymentMethod            string `json:"paymentMethod,omitempty"`
	ChannelID                string `json:"channelId,omitempty"`
	Flow                     string `json:"flow,omitempty"`
	MemberID                 *int64 `json:"memberId,omitempty"`
}

// MintFee represents a fee entry in a Flow B mint response.
type MintFee struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

// MintResponse is returned by POST /transaction/mint-request for both Flow A and Flow B.
type MintResponse struct {
	ID                 int64     `json:"id"`
	MerchantOrderID    string    `json:"merchantOrderId"`
	Reference          string    `json:"reference"`
	CheckoutURL        string    `json:"checkoutUrl"`
	PaymentURL         string    `json:"paymentUrl"`
	PaymentMethod      string    `json:"paymentMethod,omitempty"`
	VirtualAccountNo   string    `json:"virtualAccountNo,omitempty"`
	VirtualAccountName string    `json:"virtualAccountName,omitempty"`
	Amount             float64   `json:"amount,omitempty"`
	BaseAmount         float64   `json:"baseAmount,omitempty"`
	Fees               []MintFee `json:"fees,omitempty"`
	ExpiredDate        string    `json:"expiredDate,omitempty"`
}

// PaymentPayloadResponse is returned by GET /duitku-snap/checkout/payment-payload.
type PaymentPayloadResponse struct {
	ID                 int64          `json:"id"`
	MerchantOrderID    string         `json:"merchantOrderId"`
	Reference          string         `json:"reference"`
	PaymentStatus      PaymentStatus  `json:"paymentStatus"`
	UserMintStatus     UserMintStatus `json:"userMintStatus"`
	AdminMintStatus    string         `json:"adminMintStatus"`
	PaymentAmount      float64        `json:"paymentAmount"`
	ToBeMinted         string         `json:"toBeMinted"`
	TxHash             *string        `json:"txHash"`
	PaymentMethod      string         `json:"paymentMethod"`
	VirtualAccountNo   string         `json:"virtualAccountNo"`
	VirtualAccountName string         `json:"virtualAccountName"`
	ExpiredDate        string         `json:"expiredDate"`
}

// RedeemRequest is the JSON payload for POST /transaction/redeem-request.
type RedeemRequest struct {
	TxHash          string `json:"txHash"`
	NetworkChainID  string `json:"networkChainId"`
	AmountTransfer  string `json:"amountTransfer"`
	BankAccount     string `json:"bankAccount"`
	BankCode        string `json:"bankCode"`
	BankName        string `json:"bankName"`
	BankAccountName string `json:"bankAccountName"`
	WalletAddress   string `json:"walletAddress"`
	Notes           string `json:"notes,omitempty"`
	MemberID        *int64 `json:"memberId,omitempty"`
}

// RedeemResponse is returned by POST /transaction/redeem-request.
// For an idempotent replay (HTTP 200), AlreadyExists is true and RedeemRequestID is populated.
type RedeemResponse struct {
	ID                int64      `json:"id,omitempty"`
	ChainID           int64      `json:"chainId,omitempty"`
	UserID            int64      `json:"userId,omitempty"`
	Requester         string     `json:"requester,omitempty"`
	TxHash            string     `json:"txHash,omitempty"`
	FromAddress       string     `json:"fromAddress,omitempty"`
	Amount            string     `json:"amount,omitempty"`
	BankName          string     `json:"bankName,omitempty"`
	BankCode          string     `json:"bankCode,omitempty"`
	BankAccountNumber string     `json:"bankAccountNumber,omitempty"`
	BankAccountName   string     `json:"bankAccountName,omitempty"`
	CustRefNumber     string     `json:"custRefNumber,omitempty"`
	DisburseID        *int64     `json:"disburseId,omitempty"`
	BurnStatus        BurnStatus `json:"burnStatus,omitempty"`
	CreatedAt         string     `json:"createdAt,omitempty"`
	UpdatedAt         string     `json:"updatedAt,omitempty"`
	Deleted           bool       `json:"deleted,omitempty"`

	// Replay fields when txHash was already submitted (HTTP 200).
	AlreadyExists   bool  `json:"alreadyExists,omitempty"`
	RedeemRequestID int64 `json:"redeemRequestId,omitempty"`
}

// BridgeRequest is the JSON payload for POST /transaction/bridge-request.
type BridgeRequest struct {
	TxHashBurn               string `json:"txHashBurn"`
	BridgeToChainID          int64  `json:"bridgeToChainId"`
	BridgeFromChainID        int64  `json:"bridgeFromChainId"`
	Amount                   string `json:"amount"`
	BridgeNonce              string `json:"bridgeNonce"`
	DestinationWalletAddress string `json:"destinationWalletAddress"`
}

// BridgeResponse is returned by POST /transaction/bridge-request and BRIDGE history.
type BridgeResponse struct {
	ID                int64        `json:"id"`
	UserID            int64        `json:"userId"`
	BridgeFromChainID int64        `json:"bridgeFromChainId"`
	BridgeToChainID   int64        `json:"bridgeToChainId"`
	TxHashBurn        string       `json:"txHashBurn"`
	TxHashMint        *string      `json:"txHashMint"`
	QredoTxID         *string      `json:"qredoTxId"`
	SignedTx          *string      `json:"signedTx"`
	BridgeNonce       string       `json:"bridgeNonce"`
	Amount            string       `json:"amount"`
	BridgeStatus      BridgeStatus `json:"bridgeStatus"`
	Deleted           bool         `json:"deleted"`
}

// BankMethod represents a supported bank returned by GET /transaction/method.
type BankMethod struct {
	BankCode          string `json:"bankCode"`
	BankName          string `json:"bankName"`
	MaxAmountTransfer string `json:"maxAmountTransfer"`
}

// TransactionHistoryParams filters GET /transaction/user-transaction-history.
type TransactionHistoryParams struct {
	TransactionType    TransactionType
	Page               int
	Take               int
	UserMintStatus     UserMintStatus
	PaymentStatus      PaymentStatus
	BurnStatus         BurnStatus
	BridgeStatus       BridgeStatus
	MerchantOrderID    string
	OriginChainID      *int64
	DestinationChainID *int64
	AmountMax          string
	AmountMin          string
	TxHash             string
	OrderByDate        SortOrder
	OrderByAmount      SortOrder
}

// HistoryMetadata holds pagination counts in transaction history responses.
type HistoryMetadata struct {
	Page       *int `json:"page"`
	PerPage    *int `json:"perPage"`
	PageCount  *int `json:"pageCount"`
	TotalCount int  `json:"totalCount"`
}

// TransactionHistoryResponse is the paginated envelope for GET /transaction/user-transaction-history.
type TransactionHistoryResponse[T any] struct {
	StatusCode int             `json:"statusCode"`
	Message    string          `json:"message"`
	Metadata   HistoryMetadata `json:"metadata"`
	Records    []T             `json:"records"`
}

// FeeItem represents a fee breakdown line in history or callback payloads.
type FeeItem struct {
	Name   string `json:"name"`
	Amount string `json:"amount"`
}

// MintRecord represents a MINT record in transaction history.
type MintRecord struct {
	ID                       int64          `json:"id"`
	PaymentAmount            float64        `json:"paymentAmount"`
	MerchantOrderID          string         `json:"merchantOrderId"`
	ProductDetails           string         `json:"productDetails"`
	CustomerVAName           string         `json:"customerVaName"`
	Email                    string         `json:"email"`
	ChainID                  int64          `json:"chainId"`
	DestinationWalletAddress string         `json:"destinationWalletAddress"`
	ToBeMinted               string         `json:"toBeMinted"`
	MerchantUserInfo         int64          `json:"merchantUserInfo"`
	CreatedAt                string         `json:"createdAt"`
	UpdatedAt                string         `json:"updatedAt"`
	PaymentStatus            PaymentStatus  `json:"paymentStatus"`
	ExpiryTimestamp          string         `json:"expiryTimestamp"`
	Reference                string         `json:"reference"`
	TxHash                   string         `json:"txHash"`
	QredoTxID                *string        `json:"qredoTxId"`
	AdminMintStatus          string         `json:"adminMintStatus"`
	UserMintStatus           UserMintStatus `json:"userMintStatus"`
	ReportStatus             string         `json:"reportStatus"`
	RequestType              string         `json:"requestType"`
	UserID                   int64          `json:"userId"`
	RefundStatus             *string        `json:"refundStatus"`
	Fee                      float64        `json:"fee"`
	PaymentCode              string         `json:"paymentCode"`
	Fees                     []FeeItem      `json:"fees"`
}

// BurnRecord represents a BURN (redeem) record in transaction history.
type BurnRecord struct {
	ID                    int64      `json:"id"`
	UserID                int64      `json:"userId"`
	TxHash                string     `json:"txHash"`
	Amount                string     `json:"amount"`
	BankName              string     `json:"bankName"`
	BankAccountNumber     string     `json:"bankAccountNumber"`
	BurnStatus            BurnStatus `json:"burnStatus"`
	CreatedAt             string     `json:"createdAt"`
	UpdatedAt             string     `json:"updatedAt"`
	BankCode              string     `json:"bankCode"`
	CustRefNumber         string     `json:"custRefNumber"`
	DisburseID            *int64     `json:"disburseId"`
	FromAddress           string     `json:"fromAddress"`
	ChainID               int64      `json:"chainId"`
	Requester             string     `json:"requester"`
	BankAccountName       string     `json:"bankAccountName"`
	BankAccountNumberHash *string    `json:"bankAccountNumberHash"`
	Notes                 *string    `json:"notes"`
	ReportStatus          string     `json:"reportStatus"`
}

// BridgeRecord represents a BRIDGE record in transaction history.
type BridgeRecord = BridgeResponse

// AdditionalFeesParams filters GET /transaction/get-additional-fees.
type AdditionalFeesParams struct {
	FeeType  FeeType
	ChainID  string
	Payment  string
	BankCode string
}

// AdditionalFee represents a fee entry returned by GET /transaction/get-additional-fees.
type AdditionalFee struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Amount   string `json:"amount"`
	IsActive bool   `json:"isActive"`
	Deleted  bool   `json:"deleted"`
}
