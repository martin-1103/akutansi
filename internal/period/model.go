package period

import "errors"

var (
	ErrPeriodClosed    = errors.New("fiscal period is closed")
	ErrPeriodOpen      = errors.New("fiscal period is already open")
	ErrPeriodNotFound  = errors.New("fiscal period not found")
	ErrNoRetainedEarnings = errors.New("retained earnings account (302) not found")
	ErrUnbalancedClosing  = errors.New("closing entry is not balanced")
)

type PeriodResponse struct {
	ID        int64   `json:"id"`
	Year      int32   `json:"year"`
	Month     int32   `json:"month"`
	StartDate string  `json:"start_date"`
	EndDate   string  `json:"end_date"`
	Status    string  `json:"status"`
	ClosedBy  *int64  `json:"closed_by,omitempty"`
	ClosedAt  *string `json:"closed_at,omitempty"`
}

type PeriodCloseChecklist struct {
	PeriodID             int64    `json:"period_id"`
	Year                 int32    `json:"year"`
	Month                int32    `json:"month"`
	Status               string   `json:"status"`
	PendingTransactions  int      `json:"pending_transactions"`
	UnresolvedRekonItems int      `json:"unresolved_rekon_items"`
	HasClosingEntries    bool     `json:"has_closing_entries"`
	Warnings             []string `json:"warnings"`
}
