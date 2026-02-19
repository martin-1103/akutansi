package dashboard

import "github.com/jackc/pgx/v5/pgtype"

// BankBalanceCard represents one bank account card for the KPI section.
// Saldo is nil for campuran accounts with no CoA mapping.
type BankBalanceCard struct {
	BankAccountID int64           `json:"bank_account_id"`
	Name          string          `json:"name"`
	BankName      string          `json:"bank_name"`
	Purpose       string          `json:"purpose"`
	Saldo         *pgtype.Numeric `json:"saldo"` // nil = not computable
	ReconStatus   ReconBadge      `json:"recon_status"`
}

// ReconBadge summarizes reconciliation health for a bank account in the date range.
type ReconBadge struct {
	TotalSessions     int    `json:"total_sessions"`
	CompletedSessions int    `json:"completed_sessions"`
	DraftSessions     int    `json:"draft_sessions"`
	Color             string `json:"color"` // "green", "yellow", "red", "gray"
}

// IncomeExpenseCard holds the income/expense totals and net for the date range.
type IncomeExpenseCard struct {
	TotalPendapatan  pgtype.Numeric `json:"total_pendapatan"`
	TotalPengeluaran pgtype.Numeric `json:"total_pengeluaran"`
	Net              pgtype.Numeric `json:"net"` // pendapatan - pengeluaran
	// Comparison period (same date range shifted back one month)
	PrevTotalPendapatan  pgtype.Numeric `json:"prev_total_pendapatan"`
	PrevTotalPengeluaran pgtype.Numeric `json:"prev_total_pengeluaran"`
	PrevNet              pgtype.Numeric `json:"prev_net"`
}

// ReconSummary is the aggregate reconciliation status across all bank accounts.
// Used by the frontend to render a summary section (not just per-card badges).
type ReconSummary struct {
	TotalUnreconciled int `json:"total_unreconciled"` // sum of (total_sessions - completed_sessions) across all banks
	TotalAccounts     int `json:"total_accounts"`
	FullyReconciled   int `json:"fully_reconciled"` // accounts where draft_sessions == 0
}

// KPIsResponse is the full response for GET /dashboard/kpis.
type KPIsResponse struct {
	Banks         []BankBalanceCard `json:"banks"`
	IncomeExpense IncomeExpenseCard `json:"income_expense"`
	ReconSummary  ReconSummary      `json:"recon_summary"`
	DateRange     DateRange         `json:"date_range"`
}

// DateRange used in both request parsing and response echo.
type DateRange struct {
	StartDate string `json:"start_date"` // YYYY-MM-DD
	EndDate   string `json:"end_date"`   // YYYY-MM-DD
}

// AuditLogEntry is one row in the audit log panel.
type AuditLogEntry struct {
	ID          int64              `json:"id"`
	TableName   string             `json:"table_name"`
	Operation   string             `json:"operation"`
	RecordID    *int64             `json:"record_id"`
	ChangedData []byte             `json:"changed_data"` // raw JSONB, frontend may ignore
	CreatedAt   pgtype.Timestamptz `json:"created_at"`
	UserEmail   *string            `json:"user_email"`
	Summary     string             `json:"summary"`   // human-readable one-liner (e.g. "jurnal #12 diubah")
	Narrative   string             `json:"narrative"` // human-readable expanded detail (e.g. "Diubah jurnal #12: memo diperbarui")
}

// AuditLogResponse is the paginated response for GET /dashboard/audit-log.
type AuditLogResponse struct {
	Entries      []AuditLogEntry `json:"entries"`
	HasMore      bool            `json:"has_more"`
	NextBeforeID *int64          `json:"next_before_id"` // nil if no more
}
