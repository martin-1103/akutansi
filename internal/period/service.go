package period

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
