package wallet

// WalletSummaryDTO summarizes the authenticated user's personal wallet.
type WalletSummaryDTO struct {
	Status       string `json:"status"`
	Currency     string `json:"currency"`
	BalancePaisa string `json:"balancePaisa"`
}

// WalletActivityDTO represents a single ledger transaction entry for the user.
// Counterparty details, system balances, and internal reference IDs are strictly excluded.
type WalletActivityDTO struct {
	EntryID       string `json:"entryId"`
	TransactionID string `json:"transactionId"`
	Type          string `json:"type"`
	AmountPaisa   string `json:"amountPaisa"`
	CreatedAt     string `json:"createdAt"`
}

// WalletMeResponse represents the unified response for GET /api/wallet/me.
// When the user has no wallet created yet, Wallet is nil ("wallet": null) and Activity is empty ("activity": []).
type WalletMeResponse struct {
	Wallet   *WalletSummaryDTO   `json:"wallet"`
	Activity []WalletActivityDTO `json:"activity"`
}

// CashierTopUpRequest defines the payload for a cashier-authorized cash wallet credit (FR-05).
type CashierTopUpRequest struct {
	UserID           string `json:"userId,omitempty"`
	Email            string `json:"email,omitempty"`
	AmountPaisa      string `json:"amountPaisa"`
	ReceiptReference string `json:"receiptReference"`
	Description      string `json:"description,omitempty"`
}

// GatewayTopUpInitiateRequest defines the payload to start an online JazzCash wallet top-up.
type GatewayTopUpInitiateRequest struct {
	AmountPKR   int64  `json:"amountPkr"`
	CallbackURL string `json:"callbackUrl,omitempty"`
}

// TopUpResponse summarizes the result of a cashier or verified payment-gateway credit.
type TopUpResponse struct {
	TransactionID string `json:"transactionId"`
	UserID        string `json:"userId"`
	Type          string `json:"type"`
	ReferenceID   string `json:"referenceId"`
	AmountPaisa   string `json:"amountPaisa"`
	AlreadyPosted bool   `json:"alreadyPosted"`
	BalancePaisa  string `json:"balancePaisa"`
}

// ErrorResponse represents a standardized JSON error message.
type ErrorResponse struct {
	Error string `json:"error"`
}
