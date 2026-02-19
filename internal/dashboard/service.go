package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	db "gassbooks/internal/db/sqlc"
)

// Service provides dashboard data retrieval and transformation.
type Service struct {
	queries *db.Queries
}

// NewService creates a new dashboard service.
func NewService(queries *db.Queries) *Service {
	return &Service{queries: queries}
}

// GetKPIs fetches bank balances, recon status, income/expense (current + prior period) for the dashboard.
func (s *Service) GetKPIs(ctx context.Context, startDate, endDate pgtype.Date) (*KPIsResponse, error) {
	// Compute previous period: shift startDate and endDate back by one month
	prevStart, prevEnd := shiftPeriodBackOneMonth(startDate, endDate)

	// Fetch bank balances
	bankRows, err := s.queries.GetDashboardBankBalances(ctx)
	if err != nil {
		return nil, fmt.Errorf("bank balances: %w", err)
	}

	// Fetch recon status for current period
	reconRows, err := s.queries.GetDashboardReconStatus(ctx, db.GetDashboardReconStatusParams{
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		// Phase 5 table may not exist yet — graceful degradation
		reconRows = nil
	}

	// Build recon map keyed by bank_account_id
	reconMap := make(map[int64]db.GetDashboardReconStatusRow)
	for _, r := range reconRows {
		reconMap[r.BankAccountID] = r
	}

	// Assemble bank cards and accumulate recon summary counts
	banks := make([]BankBalanceCard, len(bankRows))
	summary := ReconSummary{TotalAccounts: len(bankRows)}
	for i, b := range bankRows {
		// sqlc generates Saldo as interface{} due to CASE WHEN ... ELSE NULL.
		// Convert to *pgtype.Numeric: if non-nil, parse the numeric string.
		saldo := parseSaldo(b.Saldo)

		recon := reconMap[b.BankAccountID]
		badge := buildReconBadge(recon)
		banks[i] = BankBalanceCard{
			BankAccountID: b.BankAccountID,
			Name:          b.Name,
			BankName:      b.BankName,
			Purpose:       b.Purpose,
			Saldo:         saldo,
			ReconStatus:   badge,
		}
		// Aggregate: unreconciled = total - completed
		summary.TotalUnreconciled += badge.TotalSessions - badge.CompletedSessions
		if badge.DraftSessions == 0 {
			summary.FullyReconciled++
		}
	}

	// Fetch current period income/expense
	ie, err := s.queries.GetDashboardIncomeExpense(ctx, db.GetDashboardIncomeExpenseParams{
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		return nil, fmt.Errorf("income/expense: %w", err)
	}

	// Fetch previous period income/expense for comparison
	ieP, err := s.queries.GetDashboardIncomeExpense(ctx, db.GetDashboardIncomeExpenseParams{
		StartDate: prevStart,
		EndDate:   prevEnd,
	})
	if err != nil {
		return nil, fmt.Errorf("prev income/expense: %w", err)
	}

	net := computeNet(ie.TotalPendapatan, ie.TotalPengeluaran)
	prevNet := computeNet(ieP.TotalPendapatan, ieP.TotalPengeluaran)

	return &KPIsResponse{
		Banks: banks,
		IncomeExpense: IncomeExpenseCard{
			TotalPendapatan:      ie.TotalPendapatan,
			TotalPengeluaran:     ie.TotalPengeluaran,
			Net:                  net,
			PrevTotalPendapatan:  ieP.TotalPendapatan,
			PrevTotalPengeluaran: ieP.TotalPengeluaran,
			PrevNet:              prevNet,
		},
		ReconSummary: summary,
		DateRange: DateRange{
			StartDate: startDate.Time.Format("2006-01-02"),
			EndDate:   endDate.Time.Format("2006-01-02"),
		},
	}, nil
}

// GetAuditLog returns a page of audit log entries using keyset pagination.
// limit: how many entries per page (default 25)
// beforeID: fetch entries with id < beforeID (nil = fetch latest)
// operation: filter by operation type (nil = all)
// startDate/endDate: date range filter (zero-value pgtype.Date = all time)
func (s *Service) GetAuditLog(ctx context.Context, limit int32, beforeID *int64, operation *string, startDate, endDate pgtype.Date) (*AuditLogResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	// Fetch limit+1 to detect hasMore
	rows, err := s.queries.ListDashboardAuditLog(ctx, db.ListDashboardAuditLogParams{
		Limit:     limit + 1,
		BeforeID:  beforeID,
		Operation: operation,
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		return nil, fmt.Errorf("audit log: %w", err)
	}

	hasMore := len(rows) > int(limit)
	if hasMore {
		rows = rows[:limit]
	}

	entries := make([]AuditLogEntry, len(rows))
	for i, r := range rows {
		entries[i] = AuditLogEntry{
			ID:          r.ID,
			TableName:   r.TableName,
			Operation:   r.Operation,
			RecordID:    r.RecordID,
			ChangedData: r.ChangedData,
			CreatedAt:   r.CreatedAt,
			UserEmail:   r.UserEmail,
			Summary:     buildAuditSummary(r.TableName, r.Operation, r.RecordID),
			Narrative:   buildAuditNarrative(r.TableName, r.Operation, r.RecordID, r.ChangedData),
		}
	}

	var nextBeforeID *int64
	if hasMore && len(entries) > 0 {
		last := entries[len(entries)-1].ID
		nextBeforeID = &last
	}

	return &AuditLogResponse{
		Entries:      entries,
		HasMore:      hasMore,
		NextBeforeID: nextBeforeID,
	}, nil
}

// parseSaldo converts the interface{} Saldo from sqlc (caused by CASE WHEN ... ELSE NULL)
// into a *pgtype.Numeric. Returns nil if the value is NULL (campuran accounts).
func parseSaldo(v interface{}) *pgtype.Numeric {
	if v == nil {
		return nil
	}
	var n pgtype.Numeric
	switch val := v.(type) {
	case pgtype.Numeric:
		return &val
	case string:
		if err := n.Scan(val); err == nil {
			return &n
		}
	default:
		// pgx may return numeric as pgtype.Numeric or as a string representation.
		// Try scanning through fmt.
		if err := n.Scan(fmt.Sprintf("%v", val)); err == nil {
			return &n
		}
	}
	return nil
}

// buildReconBadge computes the color badge from recon session counts.
// gray = no sessions in range, green = all completed, yellow = some draft, red = all draft or many unresolved.
func buildReconBadge(r db.GetDashboardReconStatusRow) ReconBadge {
	badge := ReconBadge{
		TotalSessions:     int(r.TotalSessions),
		CompletedSessions: int(r.CompletedSessions),
		DraftSessions:     int(r.DraftSessions),
	}
	switch {
	case r.TotalSessions == 0:
		badge.Color = "gray"
	case r.DraftSessions == 0:
		badge.Color = "green"
	case r.CompletedSessions == 0:
		badge.Color = "red"
	default:
		badge.Color = "yellow"
	}
	return badge
}

// buildAuditSummary builds a human-readable one-liner for an audit entry (used in collapsed view).
func buildAuditSummary(tableName, operation string, recordID *int64) string {
	tableLabel := map[string]string{
		"accounts":                "akun CoA",
		"bank_accounts":           "rekening bank",
		"journal_entries":         "jurnal",
		"journal_lines":           "baris jurnal",
		"raw_transactions":        "transaksi",
		"mapping_rules":           "aturan mapping",
		"fiscal_periods":          "periode fiskal",
		"users":                   "pengguna",
		"reconciliation_sessions": "sesi rekon",
		"reconciliation_items":    "item rekon",
	}
	opLabel := map[string]string{
		"INSERT": "dibuat",
		"UPDATE": "diubah",
		"DELETE": "dihapus",
	}
	tbl := tableLabel[tableName]
	if tbl == "" {
		tbl = tableName
	}
	op := opLabel[operation]
	if op == "" {
		op = operation
	}
	if recordID != nil {
		return fmt.Sprintf("%s #%d %s", tbl, *recordID, op)
	}
	return fmt.Sprintf("%s %s", tbl, op)
}

// buildAuditNarrative builds a human-readable expanded narrative for an audit entry.
// It interprets changed_data JSONB by table_name to produce a sentence describing what changed.
// This is what the user sees when they expand an audit log entry -- narrative text, not raw JSON.
//
// Examples:
//
//	journal_entries UPDATE: "Diperbarui jurnal #12: memo diubah dari 'lama' menjadi 'baru'"
//	journal_entries INSERT: "Dibuat jurnal #12 (tanggal: 2026-01-15, memo: Pembayaran jasa)"
//	bank_accounts UPDATE: "Diperbarui rekening bank #3: nama diubah menjadi 'BCA Tabungan'"
//	accounts DELETE: "Dihapus akun CoA #45"
func buildAuditNarrative(tableName, operation string, recordID *int64, changedData []byte) string {
	idStr := ""
	if recordID != nil {
		idStr = fmt.Sprintf(" #%d", *recordID)
	}

	// Parse changed_data into a map for field-level inspection.
	// changed_data typically contains {"field": {"old": ..., "new": ...}} for UPDATEs,
	// or the full row snapshot for INSERTs/DELETEs.
	var data map[string]interface{}
	if len(changedData) > 0 {
		json.Unmarshal(changedData, &data) // ignore error; degrade gracefully
	}

	opPrefix := map[string]string{
		"INSERT": "Dibuat",
		"UPDATE": "Diperbarui",
		"DELETE": "Dihapus",
	}
	prefix := opPrefix[operation]
	if prefix == "" {
		prefix = operation
	}

	tableLabel := map[string]string{
		"accounts":                "akun CoA",
		"bank_accounts":           "rekening bank",
		"journal_entries":         "jurnal",
		"journal_lines":           "baris jurnal",
		"raw_transactions":        "transaksi bank",
		"mapping_rules":           "aturan mapping",
		"fiscal_periods":          "periode fiskal",
		"users":                   "pengguna",
		"reconciliation_sessions": "sesi rekon",
		"reconciliation_items":    "item rekon",
	}
	tbl := tableLabel[tableName]
	if tbl == "" {
		tbl = tableName
	}

	base := fmt.Sprintf("%s %s%s", prefix, tbl, idStr)

	if data == nil || len(data) == 0 {
		return base
	}

	// Build per-table narrative fragments from changed_data fields.
	switch tableName {
	case "journal_entries":
		return narrativeJournalEntry(base, operation, data)
	case "bank_accounts":
		return narrativeBankAccount(base, operation, data)
	case "accounts":
		return narrativeAccount(base, operation, data)
	case "journal_lines":
		return narrativeJournalLine(base, operation, data)
	default:
		// Generic: list top-level keys that changed
		return narrativeGeneric(base, operation, data)
	}
}

// narrativeJournalEntry generates narrative for journal_entries changes.
func narrativeJournalEntry(base, operation string, data map[string]interface{}) string {
	switch operation {
	case "INSERT":
		parts := []string{base}
		if v := fieldStr(data, "entry_date"); v != "" {
			parts = append(parts, fmt.Sprintf("tanggal: %s", v))
		}
		if v := fieldStr(data, "description"); v != "" {
			parts = append(parts, fmt.Sprintf("keterangan: %s", v))
		}
		if v := fieldStr(data, "source"); v != "" {
			parts = append(parts, fmt.Sprintf("sumber: %s", v))
		}
		if len(parts) == 1 {
			return base
		}
		return parts[0] + " (" + joinStr(parts[1:], ", ") + ")"
	case "UPDATE":
		changes := extractChanges(data)
		if len(changes) == 0 {
			return base
		}
		return base + ": " + joinStr(changes, "; ")
	case "DELETE":
		return base
	}
	return base
}

// narrativeBankAccount generates narrative for bank_accounts changes.
func narrativeBankAccount(base, operation string, data map[string]interface{}) string {
	if operation == "UPDATE" {
		changes := extractChanges(data)
		if len(changes) > 0 {
			return base + ": " + joinStr(changes, "; ")
		}
	}
	return base
}

// narrativeAccount generates narrative for accounts (CoA) changes.
func narrativeAccount(base, operation string, data map[string]interface{}) string {
	if operation == "INSERT" {
		if code := fieldStr(data, "code"); code != "" {
			if name := fieldStr(data, "name"); name != "" {
				return fmt.Sprintf("%s (%s -- %s)", base, code, name)
			}
		}
	}
	if operation == "UPDATE" {
		changes := extractChanges(data)
		if len(changes) > 0 {
			return base + ": " + joinStr(changes, "; ")
		}
	}
	return base
}

// narrativeJournalLine generates narrative for journal_lines changes.
func narrativeJournalLine(base, operation string, data map[string]interface{}) string {
	if operation == "UPDATE" {
		changes := extractChanges(data)
		if len(changes) > 0 {
			return base + ": " + joinStr(changes, "; ")
		}
	}
	return base
}

// narrativeGeneric generates a generic narrative listing changed field names.
func narrativeGeneric(base, operation string, data map[string]interface{}) string {
	if operation == "UPDATE" {
		changes := extractChanges(data)
		if len(changes) > 0 {
			return base + ": " + joinStr(changes, "; ")
		}
	}
	return base
}

// extractChanges reads changed_data fields and builds human-readable change descriptions.
// Supports two common audit formats:
//   - {"field": {"old": "A", "new": "B"}}  (diff format)
//   - {"field": "value"}                    (snapshot format)
func extractChanges(data map[string]interface{}) []string {
	fieldLabels := map[string]string{
		"description":    "keterangan",
		"entry_date":     "tanggal",
		"is_void":        "void",
		"status":         "status",
		"name":           "nama",
		"bank_name":      "bank",
		"purpose":        "tujuan",
		"code":           "kode",
		"type":           "tipe",
		"normal_balance": "saldo normal",
		"amount":         "jumlah",
		"side":           "sisi",
	}
	var result []string
	for field, val := range data {
		label := fieldLabels[field]
		if label == "" {
			label = field
		}
		// Check if val is a diff object {"old": ..., "new": ...}
		if diff, ok := val.(map[string]interface{}); ok {
			oldVal := fmt.Sprintf("%v", diff["old"])
			newVal := fmt.Sprintf("%v", diff["new"])
			result = append(result, fmt.Sprintf("%s diubah dari '%s' menjadi '%s'", label, oldVal, newVal))
		}
		// Snapshot format: skip (not a meaningful change description)
	}
	return result
}

// fieldStr extracts a string value from a map, returning "" if missing or not a string.
func fieldStr(data map[string]interface{}, key string) string {
	if v, ok := data[key]; ok {
		return fmt.Sprintf("%v", v)
	}
	return ""
}

// joinStr joins a slice of strings with a separator.
func joinStr(parts []string, sep string) string {
	result := ""
	for i, p := range parts {
		if i > 0 {
			result += sep
		}
		result += p
	}
	return result
}

// computeNet subtracts pengeluaran from pendapatan.
// Both are pgtype.Numeric. For display-only, convert to float64, compute, convert back.
func computeNet(pendapatan, pengeluaran pgtype.Numeric) pgtype.Numeric {
	p, _ := pendapatan.Float64Value()
	e, _ := pengeluaran.Float64Value()
	net := p.Float64 - e.Float64
	var result pgtype.Numeric
	result.Scan(fmt.Sprintf("%.2f", net))
	return result
}

// shiftPeriodBackOneMonth computes the previous period for comparison.
// Example: Jan 1 - Jan 31 -> Dec 1 - Dec 31.
// Example: Jan 1 - Jan 15 -> Dec 1 - Dec 15.
func shiftPeriodBackOneMonth(start, end pgtype.Date) (pgtype.Date, pgtype.Date) {
	s := start.Time.AddDate(0, -1, 0)
	e := end.Time.AddDate(0, -1, 0)
	var ps, pe pgtype.Date
	ps.Scan(s.Format("2006-01-02"))
	pe.Scan(e.Format("2006-01-02"))
	return ps, pe
}

// defaultDateRange returns the first and last day of the current month in Asia/Jakarta timezone.
func defaultDateRange() (pgtype.Date, pgtype.Date) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	last := first.AddDate(0, 1, -1)
	var s, e pgtype.Date
	s.Scan(first.Format("2006-01-02"))
	e.Scan(last.Format("2006-01-02"))
	return s, e
}
