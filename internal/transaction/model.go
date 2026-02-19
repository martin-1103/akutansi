package transaction

type TransactionResponse struct {
	ID                   int64   `json:"id"`
	BankAccountID        int64   `json:"bank_account_id"`
	BankAccountName      string  `json:"bank_account_name"`
	BankName             string  `json:"bank_name"`
	TransactionDate      string  `json:"transaction_date"`
	Description          string  `json:"description"`
	Amount               string  `json:"amount"`
	Direction            string  `json:"direction"`
	BalanceAfter         string  `json:"balance_after"`
	Status               string  `json:"status"`
	CoaID                *int64  `json:"coa_id,omitempty"`
	CoaCode              *string `json:"coa_code,omitempty"`
	CoaName              *string `json:"coa_name,omitempty"`
	CategorizationSource *string `json:"categorization_source,omitempty"`
	RuleID               *int64  `json:"rule_id,omitempty"`
	CategorizedBy        *int64  `json:"categorized_by,omitempty"`
	CategorizedAt        *string `json:"categorized_at,omitempty"`
	ApprovedBy           *int64  `json:"approved_by,omitempty"`
	ApprovedAt           *string `json:"approved_at,omitempty"`
	RejectedBy           *int64  `json:"rejected_by,omitempty"`
	RejectedAt           *string `json:"rejected_at,omitempty"`
	RejectionNote        *string `json:"rejection_note,omitempty"`
	JournalEntryID       *int64  `json:"journal_entry_id,omitempty"`
}

type CategorizeRequest struct {
	CoaID int64 `json:"coa_id" binding:"required"`
}

type BulkCategorizeRequest struct {
	IDs   []int64 `json:"ids" binding:"required"`
	CoaID int64   `json:"coa_id" binding:"required"`
}

type BulkApproveRequest struct {
	IDs []int64 `json:"ids" binding:"required"`
}

type RejectRequest struct {
	Note string `json:"note" binding:"required"`
}

type BulkRejectRequest struct {
	IDs  []int64 `json:"ids" binding:"required"`
	Note string  `json:"note" binding:"required"`
}

type StatusCountResponse struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}
