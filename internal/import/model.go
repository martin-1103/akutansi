package importpkg

import "time"

// ImportStatus represents the status of an import job.
type ImportStatus string

const (
	StatusProcessing ImportStatus = "processing"
	StatusParsed     ImportStatus = "parsed"
	StatusFailed     ImportStatus = "failed"
	StatusConfirmed  ImportStatus = "confirmed"
)

// UploadResponse is returned after a file upload is accepted.
type UploadResponse struct {
	ImportID int64  `json:"import_id"`
	Status   string `json:"status"`
}

// ImportListItem represents a single import in the history list.
type ImportListItem struct {
	ID               int64     `json:"id"`
	BankAccountID    int64     `json:"bank_account_id"`
	BankAccountName  string    `json:"bank_account_name"`
	BankName         string    `json:"bank_name"`
	Filename         string    `json:"filename"`
	Status           string    `json:"status"`
	ErrorMessage     *string   `json:"error_message"`
	TransactionCount int       `json:"transaction_count"`
	CreatedAt        time.Time `json:"created_at"`
}

// PreviewTransaction represents a parsed transaction shown in the preview page.
type PreviewTransaction struct {
	Index       int    `json:"index"`
	Date        string `json:"date"`
	Description string `json:"description"`
	Amount      string `json:"amount"`
	Direction   string `json:"direction"`
	BalanceAfter string `json:"balance_after"`
	Tag         string `json:"tag"`
	Fingerprint string `json:"fingerprint"`
	IsDuplicate bool   `json:"is_duplicate"`
}

// ConfirmRequest is the payload for confirming selected transactions.
type ConfirmRequest struct {
	SelectedIndices []int `json:"selected_indices"`
}
