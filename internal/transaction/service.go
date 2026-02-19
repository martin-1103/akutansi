package transaction

import (
	"context"
	"fmt"
	"time"

	db "gassbooks/internal/db/sqlc"

	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	queries *db.Queries
}

func NewService(queries *db.Queries) *Service {
	return &Service{queries: queries}
}

func (s *Service) List(ctx context.Context, status string) ([]TransactionResponse, error) {
	if status != "" {
		rows, err := s.queries.ListTransactionsByStatus(ctx, status)
		if err != nil {
			return nil, fmt.Errorf("list transactions by status: %w", err)
		}
		result := make([]TransactionResponse, len(rows))
		for i, r := range rows {
			result[i] = statusRowToResponse(r)
		}
		return result, nil
	}

	rows, err := s.queries.ListTransactions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}
	result := make([]TransactionResponse, len(rows))
	for i, r := range rows {
		result[i] = listRowToResponse(r)
	}
	return result, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*TransactionResponse, error) {
	r, err := s.queries.GetTransactionByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}
	resp := getRowToResponse(r)
	return &resp, nil
}

func (s *Service) Categorize(ctx context.Context, id int64, coaID int64, userID int64) error {
	source := "manual"
	return s.queries.CategorizeTransaction(ctx, db.CategorizeTransactionParams{
		ID:                   id,
		CoaID:                &coaID,
		CategorizationSource: &source,
		RuleID:               nil,
		CategorizedBy:        &userID,
	})
}

func (s *Service) BulkCategorize(ctx context.Context, ids []int64, coaID int64, userID int64) error {
	return s.queries.BulkCategorize(ctx, db.BulkCategorizeParams{
		CoaID:         &coaID,
		CategorizedBy: &userID,
		Ids:           ids,
	})
}

func (s *Service) Approve(ctx context.Context, id int64, userID int64) error {
	return s.queries.ApproveTransaction(ctx, db.ApproveTransactionParams{
		ID:         id,
		ApprovedBy: &userID,
	})
}

func (s *Service) BulkApprove(ctx context.Context, ids []int64, userID int64) error {
	return s.queries.BulkApprove(ctx, db.BulkApproveParams{
		ApprovedBy: &userID,
		Ids:        ids,
	})
}

func (s *Service) Reject(ctx context.Context, id int64, note string, userID int64) error {
	return s.queries.RejectTransaction(ctx, db.RejectTransactionParams{
		ID:            id,
		RejectionNote: &note,
		RejectedBy:    &userID,
	})
}

func (s *Service) BulkReject(ctx context.Context, ids []int64, note string, userID int64) error {
	return s.queries.BulkReject(ctx, db.BulkRejectParams{
		RejectionNote: &note,
		RejectedBy:    &userID,
		Ids:           ids,
	})
}

func (s *Service) CountByStatus(ctx context.Context) ([]StatusCountResponse, error) {
	rows, err := s.queries.CountTransactionsByStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("count by status: %w", err)
	}
	result := make([]StatusCountResponse, len(rows))
	for i, r := range rows {
		result[i] = StatusCountResponse{
			Status: r.Status,
			Count:  r.Count,
		}
	}
	return result, nil
}

func timestamptzToString(t pgtype.Timestamptz) *string {
	if !t.Valid {
		return nil
	}
	s := t.Time.Format(time.RFC3339)
	return &s
}

func dateToString(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return d.Time.Format("2006-01-02")
}

func listRowToResponse(r db.ListTransactionsRow) TransactionResponse {
	return TransactionResponse{
		ID:                   r.ID,
		BankAccountID:        r.BankAccountID,
		BankAccountName:      r.BankAccountName,
		BankName:             r.BankName,
		TransactionDate:      dateToString(r.TransactionDate),
		Description:          r.Description,
		Amount:               r.Amount,
		Direction:            r.Direction,
		BalanceAfter:         r.BalanceAfter,
		Status:               r.Status,
		CoaID:                r.CoaID,
		CoaCode:              r.CoaCode,
		CoaName:              r.CoaName,
		CategorizationSource: r.CategorizationSource,
		RuleID:               r.RuleID,
		CategorizedBy:        r.CategorizedBy,
		CategorizedAt:        timestamptzToString(r.CategorizedAt),
		ApprovedBy:           r.ApprovedBy,
		ApprovedAt:           timestamptzToString(r.ApprovedAt),
		RejectedBy:           r.RejectedBy,
		RejectedAt:           timestamptzToString(r.RejectedAt),
		RejectionNote:        r.RejectionNote,
		JournalEntryID:       r.JournalEntryID,
	}
}

func statusRowToResponse(r db.ListTransactionsByStatusRow) TransactionResponse {
	return TransactionResponse{
		ID:                   r.ID,
		BankAccountID:        r.BankAccountID,
		BankAccountName:      r.BankAccountName,
		BankName:             r.BankName,
		TransactionDate:      dateToString(r.TransactionDate),
		Description:          r.Description,
		Amount:               r.Amount,
		Direction:            r.Direction,
		BalanceAfter:         r.BalanceAfter,
		Status:               r.Status,
		CoaID:                r.CoaID,
		CoaCode:              r.CoaCode,
		CoaName:              r.CoaName,
		CategorizationSource: r.CategorizationSource,
		RuleID:               r.RuleID,
		CategorizedBy:        r.CategorizedBy,
		CategorizedAt:        timestamptzToString(r.CategorizedAt),
		ApprovedBy:           r.ApprovedBy,
		ApprovedAt:           timestamptzToString(r.ApprovedAt),
		RejectedBy:           r.RejectedBy,
		RejectedAt:           timestamptzToString(r.RejectedAt),
		RejectionNote:        r.RejectionNote,
		JournalEntryID:       r.JournalEntryID,
	}
}

func getRowToResponse(r db.GetTransactionByIDRow) TransactionResponse {
	return TransactionResponse{
		ID:                   r.ID,
		BankAccountID:        r.BankAccountID,
		BankAccountName:      r.BankAccountName,
		BankName:             r.BankName,
		TransactionDate:      dateToString(r.TransactionDate),
		Description:          r.Description,
		Amount:               r.Amount,
		Direction:            r.Direction,
		BalanceAfter:         r.BalanceAfter,
		Status:               r.Status,
		CoaID:                r.CoaID,
		CoaCode:              r.CoaCode,
		CoaName:              r.CoaName,
		CategorizationSource: r.CategorizationSource,
		RuleID:               r.RuleID,
		CategorizedBy:        r.CategorizedBy,
		CategorizedAt:        timestamptzToString(r.CategorizedAt),
		ApprovedBy:           r.ApprovedBy,
		ApprovedAt:           timestamptzToString(r.ApprovedAt),
		RejectedBy:           r.RejectedBy,
		RejectedAt:           timestamptzToString(r.RejectedAt),
		RejectionNote:        r.RejectionNote,
		JournalEntryID:       r.JournalEntryID,
	}
}
