package importpkg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "gassbooks/internal/db/sqlc"
	"gassbooks/internal/parser"
)

var (
	ErrImportNotFound = errors.New("import not found")
	ErrInvalidStatus  = errors.New("invalid import status for this operation")
)

// Service handles import business logic.
type Service struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

// NewService creates a new import service.
func NewService(queries *db.Queries, pool *pgxpool.Pool) *Service {
	return &Service{queries: queries, pool: pool}
}

// CreateImport inserts a new import record with status "processing".
func (s *Service) CreateImport(ctx context.Context, bankAccountID, userID int64, filename, filePath string, fileSize int64) (db.Import, error) {
	return s.queries.CreateImport(ctx, db.CreateImportParams{
		BankAccountID: bankAccountID,
		Filename:      filename,
		FilePath:      filePath,
		FileSize:      fileSize,
		CreatedBy:     &userID,
	})
}

// GetImport returns a single import with bank account details.
func (s *Service) GetImport(ctx context.Context, importID int64) (ImportListItem, error) {
	row, err := s.queries.GetImportByID(ctx, importID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportListItem{}, ErrImportNotFound
		}
		return ImportListItem{}, err
	}
	return ImportListItem{
		ID:               row.ID,
		BankAccountID:    row.BankAccountID,
		BankAccountName:  row.BankAccountName,
		BankName:         row.BankName,
		Filename:         row.Filename,
		Status:           row.Status,
		ErrorMessage:     row.ErrorMessage,
		TransactionCount: int(derefInt32(row.TransactionCount)),
		CreatedAt:        row.CreatedAt.Time,
	}, nil
}

// ListImports returns all imports for a user.
func (s *Service) ListImports(ctx context.Context, userID int64) ([]ImportListItem, error) {
	rows, err := s.queries.ListImportsByUser(ctx, &userID)
	if err != nil {
		return nil, err
	}
	items := make([]ImportListItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, ImportListItem{
			ID:               r.ID,
			BankAccountID:    r.BankAccountID,
			BankAccountName:  r.BankAccountName,
			BankName:         r.BankName,
			Filename:         r.Filename,
			Status:           r.Status,
			ErrorMessage:     r.ErrorMessage,
			TransactionCount: int(derefInt32(r.TransactionCount)),
			CreatedAt:        r.CreatedAt.Time,
		})
	}
	return items, nil
}

// GetPreview returns parsed transactions with duplicate flags.
func (s *Service) GetPreview(ctx context.Context, importID int64) ([]PreviewTransaction, error) {
	imp, err := s.queries.GetImportByID(ctx, importID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrImportNotFound
		}
		return nil, err
	}

	if imp.Status != string(StatusParsed) {
		return nil, fmt.Errorf("import status is %q, expected %q: %w", imp.Status, StatusParsed, ErrInvalidStatus)
	}

	// Get parsed data.
	parsedData, err := s.queries.GetImportParsedData(ctx, importID)
	if err != nil {
		return nil, fmt.Errorf("get parsed data: %w", err)
	}

	var transactions []parser.ParsedTransaction
	if err := json.Unmarshal(parsedData, &transactions); err != nil {
		return nil, fmt.Errorf("unmarshal parsed data: %w", err)
	}

	// Get existing fingerprints for duplicate detection.
	existing, err := s.queries.GetExistingFingerprints(ctx, imp.BankAccountID)
	if err != nil {
		return nil, fmt.Errorf("get existing fingerprints: %w", err)
	}
	existingSet := make(map[string]bool, len(existing))
	for _, fp := range existing {
		existingSet[fp] = true
	}

	// Build preview with fingerprints and duplicate flags.
	preview := make([]PreviewTransaction, 0, len(transactions))
	withinFile := make(map[string]bool)

	for i, tx := range transactions {
		fp := ComputeFingerprint(
			imp.BankAccountID,
			tx.Date.Format("2006-01-02"),
			tx.Description,
			tx.Amount.StringFixed(2),
			tx.Direction,
		)

		isDuplicate := existingSet[fp] || withinFile[fp]
		withinFile[fp] = true

		preview = append(preview, PreviewTransaction{
			Index:        i,
			Date:         tx.Date.Format("2006-01-02"),
			Description:  tx.Description,
			Amount:       tx.Amount.StringFixed(2),
			Direction:    tx.Direction,
			BalanceAfter: tx.BalanceAfter.StringFixed(2),
			Tag:          string(tx.Tag),
			Fingerprint:  fp,
			IsDuplicate:  isDuplicate,
		})
	}

	return preview, nil
}

// ConfirmImport inserts selected transactions into raw_transactions.
func (s *Service) ConfirmImport(ctx context.Context, importID int64, selectedIndices []int, userID int64) error {
	imp, err := s.queries.GetImportByID(ctx, importID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrImportNotFound
		}
		return err
	}

	if imp.Status != string(StatusParsed) {
		return fmt.Errorf("import status is %q, expected %q: %w", imp.Status, StatusParsed, ErrInvalidStatus)
	}

	// Get parsed data.
	parsedData, err := s.queries.GetImportParsedData(ctx, importID)
	if err != nil {
		return fmt.Errorf("get parsed data: %w", err)
	}

	var transactions []parser.ParsedTransaction
	if err := json.Unmarshal(parsedData, &transactions); err != nil {
		return fmt.Errorf("unmarshal parsed data: %w", err)
	}

	// Use a DB transaction for atomicity.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	for _, idx := range selectedIndices {
		if idx < 0 || idx >= len(transactions) {
			return fmt.Errorf("invalid transaction index: %d", idx)
		}

		t := transactions[idx]
		fp := ComputeFingerprint(
			imp.BankAccountID,
			t.Date.Format("2006-01-02"),
			t.Description,
			t.Amount.StringFixed(2),
			t.Direction,
		)

		var ref *string
		if t.Reference != "" {
			ref = &t.Reference
		}

		_, err := qtx.InsertRawTransaction(ctx, db.InsertRawTransactionParams{
			BankAccountID:   imp.BankAccountID,
			TransactionDate: pgtype.Date{Time: t.Date, Valid: true},
			Description:     t.Description,
			Amount:          pgtype.Numeric{Valid: true},
			Direction:       t.Direction,
			BalanceAfter:    pgtype.Numeric{Valid: true},
			Reference:       ref,
			Fingerprint:     fp,
			ImportID:        &importID,
		})
		if err != nil {
			return fmt.Errorf("insert transaction %d: %w", idx, err)
		}
	}

	// Update import status to confirmed.
	count := int32(len(selectedIndices))
	_, err = qtx.UpdateImportStatus(ctx, db.UpdateImportStatusParams{
		ID:               importID,
		Status:           string(StatusConfirmed),
		TransactionCount: &count,
	})
	if err != nil {
		return fmt.Errorf("update import status: %w", err)
	}

	return tx.Commit(ctx)
}

// RetryImport resets a failed import to processing status.
func (s *Service) RetryImport(ctx context.Context, importID int64) error {
	imp, err := s.queries.GetImportByID(ctx, importID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrImportNotFound
		}
		return err
	}

	if imp.Status != string(StatusFailed) {
		return fmt.Errorf("import status is %q, expected %q: %w", imp.Status, StatusFailed, ErrInvalidStatus)
	}

	_, err = s.queries.UpdateImportStatus(ctx, db.UpdateImportStatusParams{
		ID:     importID,
		Status: string(StatusProcessing),
	})
	return err
}

// StagingTransaction represents a raw_transaction in the staging list.
type StagingTransaction struct {
	ID              int64     `json:"id"`
	BankAccountID   int64     `json:"bank_account_id"`
	BankAccountName string    `json:"bank_account_name"`
	BankName        string    `json:"bank_name"`
	TransactionDate string    `json:"transaction_date"`
	Description     string    `json:"description"`
	Amount          string    `json:"amount"`
	Direction       string    `json:"direction"`
	Status          string    `json:"status"`
	Fingerprint     string    `json:"fingerprint"`
	ImportID        *int64    `json:"import_id"`
	CreatedAt       time.Time `json:"created_at"`
}

// ListStaging returns raw_transactions with optional filters.
func (s *Service) ListStaging(ctx context.Context, bankAccountID *int64, dateFrom, dateTo *time.Time, search string) ([]StagingTransaction, error) {
	rows, err := s.queries.ListStagingTransactions(ctx, db.ListStagingTransactionsParams{
		BankAccountID: bankAccountID,
		DateFrom:      dateFromTime(dateFrom),
		DateTo:        dateFromTime(dateTo),
		Search:        nilIfEmpty(search),
	})
	if err != nil {
		return nil, err
	}

	items := make([]StagingTransaction, 0, len(rows))
	for _, r := range rows {
		items = append(items, StagingTransaction{
			ID:              r.ID,
			BankAccountID:   r.BankAccountID,
			BankAccountName: r.BankAccountName,
			BankName:        r.BankName,
			TransactionDate: r.TransactionDate.Time.Format("2006-01-02"),
			Description:     r.Description,
			Amount:          numericToString(r.Amount),
			Direction:       r.Direction,
			Status:          r.Status,
			Fingerprint:     r.Fingerprint,
			ImportID:        r.ImportID,
			CreatedAt:       r.CreatedAt.Time,
		})
	}
	return items, nil
}

func derefInt32(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}

func dateFromTime(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{Valid: false}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func numericToString(n pgtype.Numeric) string {
	if !n.Valid {
		return "0"
	}
	f, _ := n.Float64Value()
	if !f.Valid {
		return "0"
	}
	return fmt.Sprintf("%.2f", f.Float64)
}
