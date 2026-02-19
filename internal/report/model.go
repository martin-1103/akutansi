package report

// ReportLine represents a single account line in a financial report.
type ReportLine struct {
	AccountID     int64  `json:"account_id"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	NormalBalance string `json:"normal_balance,omitempty"`
	ParentID      *int64 `json:"parent_id"`
	Depth         int32  `json:"depth"`
	Balance       string `json:"balance"` // string decimal
}

// ComparativeLine represents a single account line with current vs previous period comparison.
type ComparativeLine struct {
	AccountID      int64    `json:"account_id"`
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	Type           string   `json:"type"`
	ParentID       *int64   `json:"parent_id"`
	Depth          int32    `json:"depth"`
	CurrentAmount  string   `json:"current_amount"`  // string decimal
	PreviousAmount string   `json:"previous_amount"` // string decimal
	Selisih        string   `json:"selisih"`          // difference
	Percentage     *float64 `json:"percentage"`       // nil if previous is zero
}

// ComparativeSummary represents totals with comparison.
type ComparativeSummary struct {
	CurrentAmount  string   `json:"current_amount"`
	PreviousAmount string   `json:"previous_amount"`
	Selisih        string   `json:"selisih"`
	Percentage     *float64 `json:"percentage"`
}

// IncomeStatementResponse is the Laporan Laba Rugi.
type IncomeStatementResponse struct {
	PeriodStart   string             `json:"period_start"`
	PeriodEnd     string             `json:"period_end"`
	CompareStart  string             `json:"compare_start,omitempty"`
	CompareEnd    string             `json:"compare_end,omitempty"`
	Revenue       []ComparativeLine  `json:"revenue"`
	Expenses      []ComparativeLine  `json:"expenses"`
	TotalRevenue  ComparativeSummary `json:"total_revenue"`
	TotalExpenses ComparativeSummary `json:"total_expenses"`
	NetIncome     ComparativeSummary `json:"net_income"`
}

// BalanceSheetResponse is the Neraca.
type BalanceSheetResponse struct {
	AsOfDate         string             `json:"as_of_date"`
	CompareDate      string             `json:"compare_date,omitempty"`
	Assets           []ComparativeLine  `json:"assets"`
	Liabilities      []ComparativeLine  `json:"liabilities"`
	Equity           []ComparativeLine  `json:"equity"`
	TotalAssets      ComparativeSummary `json:"total_assets"`
	TotalLiabilities ComparativeSummary `json:"total_liabilities"`
	TotalEquity      ComparativeSummary `json:"total_equity"`
	IsBalanced       bool               `json:"is_balanced"` // assets == liabilities + equity
}

// TrialBalanceLine represents a single account in the trial balance.
type TrialBalanceLine struct {
	AccountID     int64  `json:"account_id"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	NormalBalance string `json:"normal_balance"`
	ParentID      *int64 `json:"parent_id"`
	Depth         int32  `json:"depth"`
	TotalDebit    string `json:"total_debit"`
	TotalCredit   string `json:"total_credit"`
}

// TrialBalanceResponse is the Neraca Saldo.
type TrialBalanceResponse struct {
	PeriodStart string             `json:"period_start"`
	PeriodEnd   string             `json:"period_end"`
	Lines       []TrialBalanceLine `json:"lines"`
	TotalDebit  string             `json:"total_debit"`
	TotalCredit string             `json:"total_credit"`
	IsBalanced  bool               `json:"is_balanced"`
}

// CashFlowLine represents a single line in the cash flow statement.
type CashFlowLine struct {
	AccountID int64  `json:"account_id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Amount    string `json:"amount"` // net cash effect
}

// CashFlowCategory groups lines by operating/investing/financing.
type CashFlowCategory struct {
	Category string         `json:"category"` // operating, investing, financing
	Lines    []CashFlowLine `json:"lines"`
	Subtotal string         `json:"subtotal"`
}

// CashFlowResponse is the Laporan Arus Kas.
type CashFlowResponse struct {
	PeriodStart   string             `json:"period_start"`
	PeriodEnd     string             `json:"period_end"`
	CompareStart  string             `json:"compare_start,omitempty"`
	CompareEnd    string             `json:"compare_end,omitempty"`
	Method        string             `json:"method"` // "direct" or "indirect"
	Categories    []CashFlowCategory `json:"categories"`
	NetCashChange ComparativeSummary `json:"net_cash_change"`
	BeginBalance  string             `json:"begin_balance"`
	EndBalance    string             `json:"end_balance"`
}

// DrillDownEntry represents a single journal entry in the drill-down view.
type DrillDownEntry struct {
	ID               int64   `json:"id"`
	EntryNumber      string  `json:"entry_number"`
	EntryDate        string  `json:"entry_date"`
	EntryDescription string  `json:"entry_description"`
	Source           string  `json:"source"`
	Amount           string  `json:"amount"`
	Side             string  `json:"side"`
	LineDescription  *string `json:"line_description"`
}

// DrillDownResponse wraps drill-down entries with account info.
type DrillDownResponse struct {
	AccountID   int64            `json:"account_id"`
	AccountCode string           `json:"account_code"`
	AccountName string           `json:"account_name"`
	PeriodStart string           `json:"period_start"`
	PeriodEnd   string           `json:"period_end"`
	Entries     []DrillDownEntry `json:"entries"`
}
