package period

import (
	"context"
	"fmt"
	"math/big"
	"time"

	db "gassbooks/internal/db/sqlc"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewService(queries *db.Queries, pool ...*pgxpool.Pool) *Service {
	s := &Service{queries: queries}
	if len(pool) > 0 {
		s.pool = pool[0]
	}
	return s
}

func (s *Service) List(ctx context.Context) ([]PeriodResponse, error) {
	rows, err := s.queries.ListFiscalPeriods(ctx)
	if err != nil {
		return nil, fmt.Errorf("list periods: %w", err)
	}
	result := make([]PeriodResponse, len(rows))
	for i, r := range rows {
		result[i] = periodToResponse(r)
	}
	return result, nil
}

func (s *Service) GetOrCreate(ctx context.Context, year int32, month int32) (*PeriodResponse, error) {
	err := s.queries.EnsureFiscalPeriod(ctx, db.EnsureFiscalPeriodParams{
		Year:  year,
		Month: month,
	})
	if err != nil {
		return nil, fmt.Errorf("ensure fiscal period: %w", err)
	}

	p, err := s.queries.GetFiscalPeriodByYearMonth(ctx, db.GetFiscalPeriodByYearMonthParams{
		Year:  year,
		Month: month,
	})
	if err != nil {
		return nil, fmt.Errorf("get fiscal period: %w", err)
	}

	if p.Status == "closed" {
		return nil, ErrPeriodClosed
	}

	resp := periodToResponse(p)
	return &resp, nil
}

func (s *Service) Close(ctx context.Context, periodID int64, userID int64) error {
	return s.queries.CloseFiscalPeriod(ctx, db.CloseFiscalPeriodParams{
		ID:       periodID,
		ClosedBy: &userID,
	})
}

func (s *Service) Reopen(ctx context.Context, periodID int64) error {
	return s.queries.ReopenFiscalPeriod(ctx, periodID)
}

// GetCloseChecklist returns an advisory checklist for period close.
// Warnings are informational only -- they never block the close.
func (s *Service) GetCloseChecklist(ctx context.Context, periodID int64) (*PeriodCloseChecklist, error) {
	fp, err := s.queries.GetFiscalPeriodByID(ctx, periodID)
	if err != nil {
		return nil, ErrPeriodNotFound
	}

	// Count pending transactions in period date range
	pendingCount, err := s.queries.CountPendingTransactionsInPeriod(ctx, db.CountPendingTransactionsInPeriodParams{
		StartDate: fp.StartDate,
		EndDate:   fp.EndDate,
	})
	if err != nil {
		return nil, fmt.Errorf("count pending transactions: %w", err)
	}

	// Count unresolved reconciliation items in period
	unresolvedCount, err := s.queries.CountUnresolvedReconItemsInPeriod(ctx, db.CountUnresolvedReconItemsInPeriodParams{
		StartDate: fp.StartDate,
		EndDate:   fp.EndDate,
	})
	if err != nil {
		return nil, fmt.Errorf("count unresolved recon items: %w", err)
	}

	// Check if closing entries already exist
	closingEntries, err := s.queries.GetClosingEntriesForPeriod(ctx, periodID)
	if err != nil {
		return nil, fmt.Errorf("get closing entries: %w", err)
	}
	hasClosingEntries := len(closingEntries) > 0

	// Build warnings (advisory only)
	var warnings []string
	if pendingCount > 0 {
		warnings = append(warnings, fmt.Sprintf("Ada %d transaksi belum dikategorisasi di periode ini", pendingCount))
	}
	if unresolvedCount > 0 {
		warnings = append(warnings, fmt.Sprintf("Ada %d item rekonsiliasi belum diselesaikan", unresolvedCount))
	}
	if hasClosingEntries {
		warnings = append(warnings, "Jurnal penutup sudah dibuat untuk periode ini")
	}

	return &PeriodCloseChecklist{
		PeriodID:             periodID,
		Year:                 fp.Year,
		Month:                fp.Month,
		Status:               fp.Status,
		PendingTransactions:  int(pendingCount),
		UnresolvedRekonItems: int(unresolvedCount),
		HasClosingEntries:    hasClosingEntries,
		Warnings:             warnings,
	}, nil
}

// ClosePeriod generates automatic closing journal entries (revenue/expense to retained earnings)
// and locks the fiscal period.
func (s *Service) ClosePeriod(ctx context.Context, periodID int64, userID int64) error {
	if s.pool == nil {
		return fmt.Errorf("pool not configured for period close")
	}

	// Begin transaction
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	// Get fiscal period and verify it's open
	fp, err := qtx.GetFiscalPeriodByID(ctx, periodID)
	if err != nil {
		return ErrPeriodNotFound
	}
	if fp.Status == "closed" {
		return ErrPeriodClosed
	}

	// Get retained earnings account (code '302')
	retainedEarnings, err := qtx.GetRetainedEarningsAccount(ctx)
	if err != nil {
		return ErrNoRetainedEarnings
	}

	// Get revenue and expense balances for the period
	revenueBalances, err := qtx.GetRevenueBalancesForClosing(ctx, db.GetRevenueBalancesForClosingParams{
		StartDate: fp.StartDate,
		EndDate:   fp.EndDate,
	})
	if err != nil {
		return fmt.Errorf("get revenue balances: %w", err)
	}

	expenseBalances, err := qtx.GetExpenseBalancesForClosing(ctx, db.GetExpenseBalancesForClosingParams{
		StartDate: fp.StartDate,
		EndDate:   fp.EndDate,
	})
	if err != nil {
		return fmt.Errorf("get expense balances: %w", err)
	}

	// If no revenue or expense balances, just close without closing entries
	if len(revenueBalances) == 0 && len(expenseBalances) == 0 {
		err = qtx.CloseFiscalPeriod(ctx, db.CloseFiscalPeriodParams{
			ID:       periodID,
			ClosedBy: &userID,
		})
		if err != nil {
			return fmt.Errorf("close period: %w", err)
		}
		return tx.Commit(ctx)
	}

	// Generate closing entry number
	entryNumber := fmt.Sprintf("CLS-%04d%02d-001", fp.Year, fp.Month)

	// Create closing journal entry
	closingDesc := fmt.Sprintf("Jurnal Penutup - %s %04d", monthName(fp.Month), fp.Year)
	entry, err := qtx.CreateJournalEntry(ctx, db.CreateJournalEntryParams{
		EntryNumber:    entryNumber,
		FiscalPeriodID: periodID,
		EntryDate:      fp.EndDate,
		Description:    closingDesc,
		Source:         "closing",
		SourceRefID:    nil,
		CreatedBy:      userID,
	})
	if err != nil {
		return fmt.Errorf("create closing entry: %w", err)
	}

	lineOrder := int32(0)
	totalDebit := new(big.Float)
	totalCredit := new(big.Float)

	// Close revenue accounts: DEBIT revenue (zeroes out credit-normal balance)
	for _, rev := range revenueBalances {
		// Revenue has credit-normal balance. To close it, debit the revenue account.
		lineDesc := fmt.Sprintf("Penutup: %s - %s", rev.Code, rev.Name)
		if err := qtx.CreateJournalLine(ctx, db.CreateJournalLineParams{
			JournalEntryID: entry.ID,
			AccountID:      rev.AccountID,
			Amount:         rev.Balance,
			Side:           "debit",
			Description:    &lineDesc,
			LineOrder:      lineOrder,
		}); err != nil {
			return fmt.Errorf("create revenue closing line: %w", err)
		}
		totalDebit.Add(totalDebit, numericToBigFloat(rev.Balance))
		lineOrder++
	}

	// Close expense accounts: CREDIT expense (zeroes out debit-normal balance)
	for _, exp := range expenseBalances {
		// Expense has debit-normal balance. To close it, credit the expense account.
		lineDesc := fmt.Sprintf("Penutup: %s - %s", exp.Code, exp.Name)
		if err := qtx.CreateJournalLine(ctx, db.CreateJournalLineParams{
			JournalEntryID: entry.ID,
			AccountID:      exp.AccountID,
			Amount:         exp.Balance,
			Side:           "credit",
			Description:    &lineDesc,
			LineOrder:      lineOrder,
		}); err != nil {
			return fmt.Errorf("create expense closing line: %w", err)
		}
		totalCredit.Add(totalCredit, numericToBigFloat(exp.Balance))
		lineOrder++
	}

	// Calculate net income/loss to retained earnings
	// Net = revenue total - expense total
	// If profit (net > 0): credit retained earnings (equity increases)
	// If loss (net < 0): debit retained earnings (equity decreases)
	netIncome := new(big.Float).Sub(totalDebit, totalCredit) // debit side has revenue, credit has expense
	cmpZero := netIncome.Cmp(new(big.Float))

	if cmpZero > 0 {
		// Profit: total debits (revenue) > total credits (expense)
		// Need to credit retained earnings for the difference
		retainedAmount := bigFloatToNumeric(netIncome)
		lineDesc := fmt.Sprintf("Penutup: Laba Bersih ke %s", retainedEarnings.Name)
		if err := qtx.CreateJournalLine(ctx, db.CreateJournalLineParams{
			JournalEntryID: entry.ID,
			AccountID:      retainedEarnings.ID,
			Amount:         retainedAmount,
			Side:           "credit",
			Description:    &lineDesc,
			LineOrder:      lineOrder,
		}); err != nil {
			return fmt.Errorf("create retained earnings credit line: %w", err)
		}
	} else if cmpZero < 0 {
		// Loss: total credits (expense) > total debits (revenue)
		// Need to debit retained earnings for the difference (absolute value)
		absNetIncome := new(big.Float).Abs(netIncome)
		retainedAmount := bigFloatToNumeric(absNetIncome)
		lineDesc := fmt.Sprintf("Penutup: Rugi Bersih ke %s", retainedEarnings.Name)
		if err := qtx.CreateJournalLine(ctx, db.CreateJournalLineParams{
			JournalEntryID: entry.ID,
			AccountID:      retainedEarnings.ID,
			Amount:         retainedAmount,
			Side:           "debit",
			Description:    &lineDesc,
			LineOrder:      lineOrder,
		}); err != nil {
			return fmt.Errorf("create retained earnings debit line: %w", err)
		}
	}
	// If net == 0, no retained earnings line needed (debits already equal credits)

	// Verify closing entry is balanced
	balanced, err := qtx.CheckJournalBalance(ctx, entry.ID)
	if err != nil {
		return fmt.Errorf("check closing entry balance: %w", err)
	}
	if !balanced {
		return ErrUnbalancedClosing
	}

	// Close the fiscal period
	err = qtx.CloseFiscalPeriod(ctx, db.CloseFiscalPeriodParams{
		ID:       periodID,
		ClosedBy: &userID,
	})
	if err != nil {
		return fmt.Errorf("close period: %w", err)
	}

	return tx.Commit(ctx)
}

// ReopenPeriod voids all closing entries for the period and reopens it.
// Voiding preserves audit trail (entries are marked void, not deleted).
func (s *Service) ReopenPeriod(ctx context.Context, periodID int64, userID int64) error {
	if s.pool == nil {
		return fmt.Errorf("pool not configured for period reopen")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	// Verify period is closed
	fp, err := qtx.GetFiscalPeriodByID(ctx, periodID)
	if err != nil {
		return ErrPeriodNotFound
	}
	if fp.Status != "closed" {
		return ErrPeriodOpen
	}

	// Void all closing entries using SECURITY DEFINER function
	_, err = qtx.CallVoidClosingEntries(ctx, periodID)
	if err != nil {
		return fmt.Errorf("void closing entries: %w", err)
	}

	// Reopen the fiscal period
	err = qtx.ReopenFiscalPeriod(ctx, periodID)
	if err != nil {
		return fmt.Errorf("reopen period: %w", err)
	}

	return tx.Commit(ctx)
}

// --- Numeric helpers ---

func numericToBigFloat(n pgtype.Numeric) *big.Float {
	if !n.Valid {
		return new(big.Float)
	}
	val := new(big.Float)
	intVal := n.Int
	if intVal == nil {
		intVal = new(big.Int)
	}
	val.SetInt(intVal)
	if n.Exp < 0 {
		divisor := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-n.Exp)), nil))
		val.Quo(val, divisor)
	} else if n.Exp > 0 {
		multiplier := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n.Exp)), nil))
		val.Mul(val, multiplier)
	}
	return val
}

func bigFloatToNumeric(f *big.Float) pgtype.Numeric {
	// Convert big.Float to numeric with 2 decimal places
	// Multiply by 100, take the integer, set exp=-2
	scaled := new(big.Float).Mul(f, new(big.Float).SetInt64(100))
	intVal, _ := scaled.Int(nil)
	return pgtype.Numeric{
		Int:   intVal,
		Exp:   -2,
		Valid: true,
	}
}

func monthName(month int32) string {
	names := []string{
		"", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember",
	}
	if month >= 1 && month <= 12 {
		return names[month]
	}
	return fmt.Sprintf("Bulan-%d", month)
}

func dateToString(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return d.Time.Format("2006-01-02")
}

func timestamptzToString(t pgtype.Timestamptz) *string {
	if !t.Valid {
		return nil
	}
	s := t.Time.Format(time.RFC3339)
	return &s
}

func periodToResponse(p db.FiscalPeriod) PeriodResponse {
	return PeriodResponse{
		ID:        p.ID,
		Year:      p.Year,
		Month:     p.Month,
		StartDate: dateToString(p.StartDate),
		EndDate:   dateToString(p.EndDate),
		Status:    p.Status,
		ClosedBy:  p.ClosedBy,
		ClosedAt:  timestamptzToString(p.ClosedAt),
	}
}
