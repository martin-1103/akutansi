package journal

import (
	"context"
	"fmt"
	"log"
	"time"

	db "gassbooks/internal/db/sqlc"
	"gassbooks/internal/period"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	queries       *db.Queries
	pool          *pgxpool.Pool
	periodService *period.Service
}

func NewService(queries *db.Queries, pool *pgxpool.Pool, periodService *period.Service) *Service {
	return &Service{queries: queries, pool: pool, periodService: periodService}
}

// CreateFromApproved generates a balanced double-entry journal entry from an approved transaction.
// This is the critical function -- must be atomic via pgx transaction.
func (s *Service) CreateFromApproved(ctx context.Context, transactionID int64, userID int64) (*JournalEntryResponse, error) {
	// 1. Get the approved transaction (verify status = 'approved')
	txn, err := s.queries.GetTransactionByID(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}
	if txn.Status != "approved" {
		return nil, ErrTransactionNotApproved
	}
	if txn.CoaID == nil {
		return nil, fmt.Errorf("transaction %d has no CoA assigned", transactionID)
	}

	// 2. Get the bank account to determine the cash/bank-side CoA
	bankAccount, err := s.queries.GetBankAccountByID(ctx, txn.BankAccountID)
	if err != nil {
		return nil, fmt.Errorf("get bank account: %w", err)
	}
	if bankAccount.DefaultCoaID == nil {
		// Campuran account has no default CoA -- cannot auto-generate
		log.Printf("[journal] WARNING: bank account %d (%s) has no default_coa_id (campuran); skipping journal generation for transaction %d", bankAccount.ID, bankAccount.Name, transactionID)
		return nil, ErrNoBankCoA
	}
	bankCoaID := *bankAccount.DefaultCoaID

	// 3. Resolve fiscal period for the transaction date
	txDate := txn.TransactionDate.Time
	year := int32(txDate.Year())
	month := int32(txDate.Month())

	fp, err := s.periodService.GetOrCreate(ctx, year, month)
	if err != nil {
		if err == period.ErrPeriodClosed {
			return nil, ErrPeriodClosed
		}
		return nil, fmt.Errorf("get/create fiscal period: %w", err)
	}

	// 4. Begin pgx transaction for atomic journal creation
	pgxTx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer pgxTx.Rollback(ctx)

	qtx := s.queries.WithTx(pgxTx)

	// 5. Generate entry number: JE-YYYYMM-NNNN
	prefix := fmt.Sprintf("JE-%04d%02d-", year, month)
	entryNumber, err := qtx.NextEntryNumber(ctx, prefix)
	if err != nil {
		return nil, fmt.Errorf("next entry number: %w", err)
	}

	// 6. Create journal entry header
	entry, err := qtx.CreateJournalEntry(ctx, db.CreateJournalEntryParams{
		EntryNumber:    entryNumber,
		FiscalPeriodID: fp.ID,
		EntryDate:      txn.TransactionDate,
		Description:    txn.Description,
		Source:         "bank_upload",
		SourceRefID:    &transactionID,
		CreatedBy:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("create journal entry: %w", err)
	}

	// 7. Create two journal lines based on transaction direction
	// Amount from the transaction (already pgtype.Numeric in the raw_transaction)
	// We need to parse the amount string to pgtype.Numeric
	amount := pgtype.Numeric{}
	if err := amount.Scan(txn.Amount); err != nil {
		return nil, fmt.Errorf("parse amount %q: %w", txn.Amount, err)
	}

	var debitAccountID, creditAccountID int64
	if txn.Direction == "credit" {
		// Credit transaction = dana masuk (incoming money)
		// DEBIT the bank's CoA (cash/bank asset increases)
		// CREDIT the transaction's assigned CoA (e.g., revenue)
		debitAccountID = bankCoaID
		creditAccountID = *txn.CoaID
	} else {
		// Debit transaction = dana keluar (outgoing money)
		// DEBIT the transaction's assigned CoA (e.g., expense)
		// CREDIT the bank's CoA (cash/bank asset decreases)
		debitAccountID = *txn.CoaID
		creditAccountID = bankCoaID
	}

	// Create debit line
	if err := qtx.CreateJournalLine(ctx, db.CreateJournalLineParams{
		JournalEntryID: entry.ID,
		AccountID:      debitAccountID,
		Amount:         amount,
		Side:           "debit",
		Description:    &txn.Description,
		LineOrder:      1,
	}); err != nil {
		return nil, fmt.Errorf("create debit line: %w", err)
	}

	// Create credit line
	if err := qtx.CreateJournalLine(ctx, db.CreateJournalLineParams{
		JournalEntryID: entry.ID,
		AccountID:      creditAccountID,
		Amount:         amount,
		Side:           "credit",
		Description:    &txn.Description,
		LineOrder:      2,
	}); err != nil {
		return nil, fmt.Errorf("create credit line: %w", err)
	}

	// 8. Check balance
	balanced, err := qtx.CheckJournalBalance(ctx, entry.ID)
	if err != nil {
		return nil, fmt.Errorf("check balance: %w", err)
	}
	if !balanced {
		return nil, ErrUnbalancedEntry
	}

	// 9. Mark transaction as posted
	if err := qtx.MarkTransactionPosted(ctx, db.MarkTransactionPostedParams{
		ID:             transactionID,
		JournalEntryID: &entry.ID,
	}); err != nil {
		return nil, fmt.Errorf("mark transaction posted: %w", err)
	}

	// 10. Commit transaction
	if err := pgxTx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	// Build response
	resp := entryToResponse(entry, year, month)
	return &resp, nil
}

// CreateManualJournal creates a balanced 1-debit + 1-credit journal entry from user input.
func (s *Service) CreateManualJournal(ctx context.Context, req CreateManualJournalRequest, userID int64) (*JournalEntryResponse, error) {
	// 1. Parse entry date
	entryDate, err := time.Parse("2006-01-02", req.EntryDate)
	if err != nil {
		return nil, fmt.Errorf("invalid entry_date format: %w", err)
	}

	// 2. Parse amount string to pgtype.Numeric
	var amount pgtype.Numeric
	if err := amount.Scan(req.Amount); err != nil {
		return nil, fmt.Errorf("invalid amount: %w", err)
	}

	// 3. Validate debit and credit accounts are different
	if req.DebitAccountID == req.CreditAccountID {
		return nil, fmt.Errorf("debit and credit accounts must be different")
	}

	// 4. Resolve fiscal period
	year := int32(entryDate.Year())
	month := int32(entryDate.Month())
	fp, err := s.periodService.GetOrCreate(ctx, year, month)
	if err != nil {
		if err == period.ErrPeriodClosed {
			return nil, ErrPeriodClosed
		}
		return nil, fmt.Errorf("resolve fiscal period: %w", err)
	}

	// 5. Begin pgx transaction
	pgxTx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer pgxTx.Rollback(ctx)

	qtx := s.queries.WithTx(pgxTx)

	// 6. Generate entry number
	prefix := fmt.Sprintf("JE-%04d%02d-", year, month)
	entryNumber, err := qtx.NextEntryNumber(ctx, prefix)
	if err != nil {
		return nil, fmt.Errorf("next entry number: %w", err)
	}

	// 7. Create journal entry header
	entry, err := qtx.CreateJournalEntry(ctx, db.CreateJournalEntryParams{
		EntryNumber:    entryNumber,
		FiscalPeriodID: fp.ID,
		EntryDate:      pgtype.Date{Time: entryDate, Valid: true},
		Description:    req.Description,
		Source:         "manual",
		SourceRefID:    nil,
		CreatedBy:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("create journal entry: %w", err)
	}

	// 8. Create debit line
	desc := req.Description
	if err := qtx.CreateJournalLine(ctx, db.CreateJournalLineParams{
		JournalEntryID: entry.ID,
		AccountID:      req.DebitAccountID,
		Amount:         amount,
		Side:           "debit",
		Description:    &desc,
		LineOrder:      0,
	}); err != nil {
		return nil, fmt.Errorf("create debit line: %w", err)
	}

	// 9. Create credit line
	if err := qtx.CreateJournalLine(ctx, db.CreateJournalLineParams{
		JournalEntryID: entry.ID,
		AccountID:      req.CreditAccountID,
		Amount:         amount,
		Side:           "credit",
		Description:    &desc,
		LineOrder:      1,
	}); err != nil {
		return nil, fmt.Errorf("create credit line: %w", err)
	}

	// 10. Check balance
	balanced, err := qtx.CheckJournalBalance(ctx, entry.ID)
	if err != nil {
		return nil, fmt.Errorf("check balance: %w", err)
	}
	if !balanced {
		return nil, ErrUnbalancedEntry
	}

	// 11. Commit
	if err := pgxTx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	resp := entryToResponse(entry, year, month)
	return &resp, nil
}

// VoidEntry creates a reversal entry for an existing journal entry and marks the original as voided.
func (s *Service) VoidEntry(ctx context.Context, entryID int64, reason string, userID int64) (*JournalEntryResponse, error) {
	// 1. Begin pgx transaction
	pgxTx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer pgxTx.Rollback(ctx)

	qtx := s.queries.WithTx(pgxTx)

	// 2. Get the original journal entry
	original, err := qtx.GetJournalEntry(ctx, entryID)
	if err != nil {
		return nil, ErrNotFound
	}

	// 3. Check if already voided
	if original.IsVoid {
		return nil, ErrAlreadyVoided
	}

	// 4. Check if fiscal period is still open
	fp, err := s.periodService.GetOrCreate(ctx, original.Year, original.Month)
	if err != nil {
		if err == period.ErrPeriodClosed {
			return nil, ErrPeriodClosed
		}
		return nil, fmt.Errorf("check fiscal period: %w", err)
	}

	// 5. Get all journal lines of the original entry
	lines, err := qtx.GetJournalLines(ctx, entryID)
	if err != nil {
		return nil, fmt.Errorf("get journal lines: %w", err)
	}

	// 6. Generate a new entry number for the reversal using today's date in Asia/Jakarta
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)
	reversalYear := int32(now.Year())
	reversalMonth := int32(now.Month())
	prefix := fmt.Sprintf("JE-%04d%02d-", reversalYear, reversalMonth)
	entryNumber, err := qtx.NextEntryNumber(ctx, prefix)
	if err != nil {
		return nil, fmt.Errorf("next entry number: %w", err)
	}

	// 7. Create reversal journal entry
	voidDesc := fmt.Sprintf("Void: %s - %s", original.EntryNumber, reason)
	reversal, err := qtx.CreateJournalEntry(ctx, db.CreateJournalEntryParams{
		EntryNumber:    entryNumber,
		FiscalPeriodID: fp.ID,
		EntryDate:      pgtype.Date{Time: now, Valid: true},
		Description:    voidDesc,
		Source:         "void",
		SourceRefID:    &entryID,
		CreatedBy:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("create reversal entry: %w", err)
	}

	// 8. Create reversed journal lines (swap sides)
	for i, line := range lines {
		reversedSide := "credit"
		if line.Side == "credit" {
			reversedSide = "debit"
		}
		if err := qtx.CreateJournalLine(ctx, db.CreateJournalLineParams{
			JournalEntryID: reversal.ID,
			AccountID:      line.AccountID,
			Amount:         line.Amount,
			Side:           reversedSide,
			Description:    line.Description,
			LineOrder:      int32(i),
		}); err != nil {
			return nil, fmt.Errorf("create reversal line: %w", err)
		}
	}

	// 9. Check balance on reversal entry
	balanced, err := qtx.CheckJournalBalance(ctx, reversal.ID)
	if err != nil {
		return nil, fmt.Errorf("check reversal balance: %w", err)
	}
	if !balanced {
		return nil, ErrUnbalancedEntry
	}

	// 10. Mark original as voided via SECURITY DEFINER function
	if err := qtx.CallVoidJournalEntry(ctx, db.CallVoidJournalEntryParams{
		PEntryID:     entryID,
		PVoidReason:  reason,
		PVoidEntryID: reversal.ID,
	}); err != nil {
		return nil, fmt.Errorf("void original entry: %w", err)
	}

	// 11. If original was from bank_upload, reset transaction to approved
	if original.Source == "bank_upload" && original.SourceRefID != nil {
		if err := qtx.UnpostTransaction(ctx, *original.SourceRefID); err != nil {
			log.Printf("[journal] WARNING: failed to unpost transaction %d: %v", *original.SourceRefID, err)
		}
	}

	// 12. Commit
	if err := pgxTx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	resp := entryToResponse(reversal, reversalYear, reversalMonth)
	return &resp, nil
}

// ListEntries returns journal entries optionally filtered by date range.
func (s *Service) ListEntries(ctx context.Context, startDate, endDate string) ([]JournalEntryResponse, error) {
	if startDate == "" || endDate == "" {
		rows, err := s.queries.ListJournalEntriesAll(ctx)
		if err != nil {
			return nil, fmt.Errorf("list entries all: %w", err)
		}
		result := make([]JournalEntryResponse, len(rows))
		for i, r := range rows {
			result[i] = listAllRowToResponse(r)
		}
		return result, nil
	}

	sd, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, fmt.Errorf("parse start_date: %w", err)
	}
	ed, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, fmt.Errorf("parse end_date: %w", err)
	}

	rows, err := s.queries.ListJournalEntries(ctx, db.ListJournalEntriesParams{
		Column1: pgtype.Date{Time: sd, Valid: true},
		Column2: pgtype.Date{Time: ed, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}

	result := make([]JournalEntryResponse, len(rows))
	for i, r := range rows {
		result[i] = listRowToResponse(r)
	}
	return result, nil
}

// GetEntry returns a single journal entry with its lines.
func (s *Service) GetEntry(ctx context.Context, id int64) (*JournalEntryResponse, error) {
	entry, err := s.queries.GetJournalEntry(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get entry: %w", err)
	}

	lines, err := s.queries.GetJournalLines(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get lines: %w", err)
	}

	resp := getEntryRowToResponse(entry)
	resp.Lines = make([]JournalLineResponse, len(lines))
	for i, l := range lines {
		resp.Lines[i] = lineRowToResponse(l)
	}

	return &resp, nil
}

// GetAccountLedger returns all journal lines for a specific account within a date range.
func (s *Service) GetAccountLedger(ctx context.Context, accountID int64, startDate, endDate string) ([]LedgerEntryResponse, error) {
	sd, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, fmt.Errorf("parse start_date: %w", err)
	}
	ed, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, fmt.Errorf("parse end_date: %w", err)
	}

	rows, err := s.queries.GetAccountLedger(ctx, db.GetAccountLedgerParams{
		AccountID: accountID,
		Column2:   pgtype.Date{Time: sd, Valid: true},
		Column3:   pgtype.Date{Time: ed, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("get account ledger: %w", err)
	}

	result := make([]LedgerEntryResponse, len(rows))
	for i, r := range rows {
		result[i] = ledgerRowToResponse(r)
	}
	return result, nil
}

// --- Response mappers ---

func dateToString(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return d.Time.Format("2006-01-02")
}

func timestamptzToString(t pgtype.Timestamptz) string {
	if !t.Valid {
		return ""
	}
	return t.Time.Format(time.RFC3339)
}

func entryToResponse(e db.JournalEntry, year, month int32) JournalEntryResponse {
	return JournalEntryResponse{
		ID:          e.ID,
		EntryNumber: e.EntryNumber,
		EntryDate:   dateToString(e.EntryDate),
		Description: e.Description,
		Source:      e.Source,
		SourceRefID: e.SourceRefID,
		IsVoid:      e.IsVoid,
		VoidReason:  e.VoidReason,
		VoidEntryID: e.VoidEntryID,
		Year:        year,
		Month:       month,
		CreatedAt:   timestamptzToString(e.CreatedAt),
	}
}

func listRowToResponse(r db.ListJournalEntriesRow) JournalEntryResponse {
	return JournalEntryResponse{
		ID:          r.ID,
		EntryNumber: r.EntryNumber,
		EntryDate:   dateToString(r.EntryDate),
		Description: r.Description,
		Source:      r.Source,
		SourceRefID: r.SourceRefID,
		IsVoid:      r.IsVoid,
		VoidReason:  r.VoidReason,
		VoidEntryID: r.VoidEntryID,
		Year:        r.Year,
		Month:       r.Month,
		CreatedAt:   timestamptzToString(r.CreatedAt),
	}
}

func listAllRowToResponse(r db.ListJournalEntriesAllRow) JournalEntryResponse {
	return JournalEntryResponse{
		ID:          r.ID,
		EntryNumber: r.EntryNumber,
		EntryDate:   dateToString(r.EntryDate),
		Description: r.Description,
		Source:      r.Source,
		SourceRefID: r.SourceRefID,
		IsVoid:      r.IsVoid,
		VoidReason:  r.VoidReason,
		VoidEntryID: r.VoidEntryID,
		Year:        r.Year,
		Month:       r.Month,
		CreatedAt:   timestamptzToString(r.CreatedAt),
	}
}

func getEntryRowToResponse(r db.GetJournalEntryRow) JournalEntryResponse {
	return JournalEntryResponse{
		ID:          r.ID,
		EntryNumber: r.EntryNumber,
		EntryDate:   dateToString(r.EntryDate),
		Description: r.Description,
		Source:      r.Source,
		SourceRefID: r.SourceRefID,
		IsVoid:      r.IsVoid,
		VoidReason:  r.VoidReason,
		VoidEntryID: r.VoidEntryID,
		Year:        r.Year,
		Month:       r.Month,
		CreatedAt:   timestamptzToString(r.CreatedAt),
	}
}

func lineRowToResponse(r db.GetJournalLinesRow) JournalLineResponse {
	return JournalLineResponse{
		ID:          r.ID,
		AccountID:   r.AccountID,
		AccountCode: r.AccountCode,
		AccountName: r.AccountName,
		Amount:      r.AmountStr,
		Side:        r.Side,
		Description: r.Description,
	}
}

func ledgerRowToResponse(r db.GetAccountLedgerRow) LedgerEntryResponse {
	return LedgerEntryResponse{
		JournalEntryID:   r.JournalEntryID,
		EntryNumber:      r.EntryNumber,
		EntryDate:        dateToString(r.EntryDate),
		EntryDescription: r.EntryDescription,
		LineDescription:  r.LineDescription,
		Amount:           r.AmountStr,
		Side:             r.Side,
		Source:           r.Source,
		IsVoid:           r.IsVoid,
	}
}
