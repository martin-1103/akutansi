package reconciliation

// Request types

type CreateSessionRequest struct {
	BankAccountID     int64   `json:"bank_account_id" binding:"required"`
	PeriodStart       string  `json:"period_start" binding:"required"`      // "2026-01-01"
	PeriodEnd         string  `json:"period_end" binding:"required"`        // "2026-01-31"
	BankBalance       *string `json:"bank_balance"`                         // manual override, nullable
	BankBalanceSource string  `json:"bank_balance_source"`                  // "auto" or "manual"
	Notes             string  `json:"notes"`
}

type UpdateSessionRequest struct {
	BankBalance       *string `json:"bank_balance"`
	BankBalanceSource string  `json:"bank_balance_source"`
	Status            string  `json:"status"`                                 // "draft" or "completed"
	Notes             string  `json:"notes"`
	SessionState      *string `json:"session_state"`                          // JSON string for UI state
	ExpectedUpdatedAt string  `json:"expected_updated_at" binding:"required"` // optimistic lock
}

type CreateItemRequest struct {
	Description string `json:"description" binding:"required"`
	Amount      string `json:"amount" binding:"required"`
	ItemType    string `json:"item_type" binding:"required"` // "book_only", "bank_only", "amount_mismatch"
}

type ResolveItemRequest struct {
	Resolution      string `json:"resolution" binding:"required"` // "adjustment_journal" or "acknowledged"
	ResolutionRefID *int64 `json:"resolution_ref_id"`             // journal_entry_id if adjustment
}

// Response types

type SessionResponse struct {
	ID                int64   `json:"id"`
	BankAccountID     int64   `json:"bank_account_id"`
	BankAccountName   string  `json:"bank_account_name"`
	BankName          string  `json:"bank_name"`
	PeriodStart       string  `json:"period_start"`
	PeriodEnd         string  `json:"period_end"`
	BookBalance       string  `json:"book_balance"`
	BankBalance       string  `json:"bank_balance"`
	BankBalanceSource string  `json:"bank_balance_source"`
	Difference        string  `json:"difference"` // book - bank
	Status            string  `json:"status"`
	Notes             *string `json:"notes"`
	SessionState      *string `json:"session_state"`
	UnresolvedCount   int     `json:"unresolved_count"`
	CreatedBy         int64   `json:"created_by"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
}

type ItemResponse struct {
	ID              int64   `json:"id"`
	SessionID       int64   `json:"session_id"`
	Description     string  `json:"description"`
	Amount          string  `json:"amount"`
	ItemType        string  `json:"item_type"`
	Resolution      *string `json:"resolution"`
	ResolutionRefID *int64  `json:"resolution_ref_id"`
	ResolvedBy      *int64  `json:"resolved_by"`
	ResolvedAt      *string `json:"resolved_at"`
	CreatedAt       string  `json:"created_at"`
}
