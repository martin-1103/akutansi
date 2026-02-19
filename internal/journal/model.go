package journal

import "errors"

type JournalEntryResponse struct {
	ID          int64                 `json:"id"`
	EntryNumber string                `json:"entry_number"`
	EntryDate   string                `json:"entry_date"`
	Description string                `json:"description"`
	Source      string                `json:"source"`
	SourceRefID *int64                `json:"source_ref_id"`
	IsVoid      bool                  `json:"is_void"`
	VoidReason  *string               `json:"void_reason"`
	VoidEntryID *int64                `json:"void_entry_id"`
	Year        int32                 `json:"year"`
	Month       int32                 `json:"month"`
	CreatedAt   string                `json:"created_at"`
	Lines       []JournalLineResponse `json:"lines,omitempty"`
}

type JournalLineResponse struct {
	ID          int64   `json:"id"`
	AccountID   int64   `json:"account_id"`
	AccountCode string  `json:"account_code"`
	AccountName string  `json:"account_name"`
	Amount      string  `json:"amount"`
	Side        string  `json:"side"`
	Description *string `json:"description"`
}

type CreateManualJournalRequest struct {
	EntryDate       string `json:"entry_date" binding:"required"`
	Description     string `json:"description" binding:"required"`
	DebitAccountID  int64  `json:"debit_account_id" binding:"required"`
	CreditAccountID int64  `json:"credit_account_id" binding:"required"`
	Amount          string `json:"amount" binding:"required"`
}

type VoidRequest struct {
	Reason string `json:"reason" binding:"required"`
}

type LedgerEntryResponse struct {
	JournalEntryID   int64   `json:"journal_entry_id"`
	EntryNumber      string  `json:"entry_number"`
	EntryDate        string  `json:"entry_date"`
	EntryDescription string  `json:"entry_description"`
	LineDescription  *string `json:"line_description"`
	Amount           string  `json:"amount"`
	Side             string  `json:"side"`
	Source           string  `json:"source"`
	IsVoid           bool    `json:"is_void"`
}

// Errors
var ErrUnbalancedEntry = errors.New("journal entry is not balanced")
var ErrPeriodClosed = errors.New("fiscal period is closed")
var ErrAlreadyVoided = errors.New("journal entry is already voided")
var ErrNotFound = errors.New("journal entry not found")
var ErrTransactionNotApproved = errors.New("transaction is not in approved status")
var ErrNoBankCoA = errors.New("bank account has no default CoA (campuran); cannot auto-generate journal")
