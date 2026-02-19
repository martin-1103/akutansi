package reconciliation

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	db "gassbooks/internal/db/sqlc"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrConflict        = errors.New("session was modified by another user")
	ErrSessionNotFound = errors.New("reconciliation session not found")
	ErrBankAccountNoCoA = errors.New("bank account has no linked CoA account")
	ErrUnresolvedItems = errors.New("semua item penyesuaian harus diselesaikan sebelum sesi dapat diselesaikan")
)

type Service struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewService(queries *db.Queries, pool *pgxpool.Pool) *Service {
	return &Service{queries: queries, pool: pool}
}

func (s *Service) CreateSession(ctx context.Context, userID int64, req CreateSessionRequest) (*SessionResponse, error) {
	// Parse dates
	periodStart, err := time.Parse("2006-01-02", req.PeriodStart)
	if err != nil {
		return nil, fmt.Errorf("invalid period_start: %w", err)
	}
	periodEnd, err := time.Parse("2006-01-02", req.PeriodEnd)
	if err != nil {
		return nil, fmt.Errorf("invalid period_end: %w", err)
	}

	// Look up bank account to find default_coa_id
	bankAccount, err := s.queries.GetBankAccountByID(ctx, req.BankAccountID)
	if err != nil {
		return nil, fmt.Errorf("get bank account: %w", err)
	}
	if bankAccount.DefaultCoaID == nil {
		return nil, ErrBankAccountNoCoA
	}
	bankCoaID := *bankAccount.DefaultCoaID

	// Calculate book balance from journal_lines
	endDate := pgtype.Date{Time: periodEnd, Valid: true}
	bookBalance, err := s.queries.GetBookBalance(ctx, db.GetBookBalanceParams{
		BankCoaID: bankCoaID,
		EndDate:   endDate,
	})
	if err != nil {
		return nil, fmt.Errorf("get book balance: %w", err)
	}

	// Calculate bank balance
	var bankBalance pgtype.Numeric
	if req.BankBalanceSource == "manual" && req.BankBalance != nil {
		if err := bankBalance.Scan(*req.BankBalance); err != nil {
			return nil, fmt.Errorf("invalid bank_balance: %w", err)
		}
	} else {
		req.BankBalanceSource = "auto"
		bankBalance, err = s.queries.GetBankBalanceFromMutations(ctx, db.GetBankBalanceFromMutationsParams{
			BankAccountID: req.BankAccountID,
			EndDate:       endDate,
		})
		if err != nil {
			return nil, fmt.Errorf("get bank balance from mutations: %w", err)
		}
	}

	// Prepare notes
	var notes *string
	if req.Notes != "" {
		notes = &req.Notes
	}

	// Create session
	session, err := s.queries.CreateReconciliationSession(ctx, db.CreateReconciliationSessionParams{
		BankAccountID:     req.BankAccountID,
		PeriodStart:       pgtype.Date{Time: periodStart, Valid: true},
		PeriodEnd:         endDate,
		BookBalance:       bookBalance,
		BankBalance:       bankBalance,
		BankBalanceSource: req.BankBalanceSource,
		Notes:             notes,
		SessionState:      nil,
		CreatedBy:         userID,
	})
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	diff := subtractNumeric(bookBalance, bankBalance)
	resp := sessionToResponse(session, bankAccount.Name, bankAccount.BankName, diff, 0)
	return &resp, nil
}

func (s *Service) GetSession(ctx context.Context, id int64) (*SessionResponse, error) {
	row, err := s.queries.GetReconciliationSession(ctx, id)
	if err != nil {
		return nil, ErrSessionNotFound
	}

	// Count unresolved items
	unresolvedCount, err := s.queries.CountUnresolvedItems(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("count unresolved items: %w", err)
	}

	// Recalculate book balance fresh (may have changed since session creation)
	bankAccount, err := s.queries.GetBankAccountByID(ctx, row.BankAccountID)
	if err != nil {
		return nil, fmt.Errorf("get bank account: %w", err)
	}
	if bankAccount.DefaultCoaID != nil {
		freshBookBalance, err := s.queries.GetBookBalance(ctx, db.GetBookBalanceParams{
			BankCoaID: *bankAccount.DefaultCoaID,
			EndDate:   row.PeriodEnd,
		})
		if err == nil {
			row.BookBalance = freshBookBalance
		}
	}

	diff := subtractNumeric(row.BookBalance, row.BankBalance)
	resp := getSessionRowToResponse(row, diff, int(unresolvedCount))
	return &resp, nil
}

func (s *Service) ListSessions(ctx context.Context) ([]SessionResponse, error) {
	rows, err := s.queries.ListReconciliationSessions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}

	result := make([]SessionResponse, len(rows))
	for i, row := range rows {
		unresolvedCount, _ := s.queries.CountUnresolvedItems(ctx, row.ID)
		diff := subtractNumeric(row.BookBalance, row.BankBalance)
		result[i] = listSessionRowToResponse(row, diff, int(unresolvedCount))
	}
	return result, nil
}

func (s *Service) UpdateSession(ctx context.Context, id int64, userID int64, req UpdateSessionRequest) (*SessionResponse, error) {
	// Parse expected_updated_at for optimistic locking
	expectedUpdatedAt, err := time.Parse(time.RFC3339, req.ExpectedUpdatedAt)
	if err != nil {
		// Try with nanosecond precision
		expectedUpdatedAt, err = time.Parse(time.RFC3339Nano, req.ExpectedUpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("invalid expected_updated_at: %w", err)
		}
	}

	// If completing, check unresolved items first
	if req.Status == "completed" {
		count, err := s.queries.CountUnresolvedItems(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("count unresolved items: %w", err)
		}
		if count > 0 {
			return nil, ErrUnresolvedItems
		}
	}

	// Get current session to lookup bank account
	currentSession, err := s.queries.GetReconciliationSession(ctx, id)
	if err != nil {
		return nil, ErrSessionNotFound
	}

	// Determine bank balance
	var bankBalance pgtype.Numeric
	bankBalanceSource := req.BankBalanceSource
	if bankBalanceSource == "" {
		bankBalanceSource = currentSession.BankBalanceSource
	}

	if bankBalanceSource == "manual" && req.BankBalance != nil {
		if err := bankBalance.Scan(*req.BankBalance); err != nil {
			return nil, fmt.Errorf("invalid bank_balance: %w", err)
		}
	} else if bankBalanceSource == "auto" {
		bankBalance, err = s.queries.GetBankBalanceFromMutations(ctx, db.GetBankBalanceFromMutationsParams{
			BankAccountID: currentSession.BankAccountID,
			EndDate:       currentSession.PeriodEnd,
		})
		if err != nil {
			return nil, fmt.Errorf("get bank balance: %w", err)
		}
	} else {
		bankBalance = currentSession.BankBalance
	}

	// Recalculate book balance
	bookBalance := currentSession.BookBalance
	bankAccount, err := s.queries.GetBankAccountByID(ctx, currentSession.BankAccountID)
	if err == nil && bankAccount.DefaultCoaID != nil {
		freshBookBalance, err := s.queries.GetBookBalance(ctx, db.GetBookBalanceParams{
			BankCoaID: *bankAccount.DefaultCoaID,
			EndDate:   currentSession.PeriodEnd,
		})
		if err == nil {
			bookBalance = freshBookBalance
		}
	}

	// Prepare notes
	var notes *string
	if req.Notes != "" {
		notes = &req.Notes
	} else {
		notes = currentSession.Notes
	}

	// Prepare session state
	var sessionState []byte
	if req.SessionState != nil {
		sessionState = []byte(*req.SessionState)
	} else {
		sessionState = currentSession.SessionState
	}

	// Determine status
	status := req.Status
	if status == "" {
		status = currentSession.Status
	}

	updated, err := s.queries.UpdateReconciliationSession(ctx, db.UpdateReconciliationSessionParams{
		BookBalance:       bookBalance,
		BankBalance:       bankBalance,
		BankBalanceSource: bankBalanceSource,
		Status:            status,
		Notes:             notes,
		SessionState:      sessionState,
		ID:                id,
		ExpectedUpdatedAt: pgtype.Timestamptz{Time: expectedUpdatedAt, Valid: true},
	})
	if err != nil {
		// If no rows returned (pgx returns no rows error), it's a conflict
		return nil, ErrConflict
	}

	unresolvedCount, _ := s.queries.CountUnresolvedItems(ctx, id)
	diff := subtractNumeric(updated.BookBalance, updated.BankBalance)
	resp := updatedSessionToResponse(updated, bankAccount.Name, bankAccount.BankName, diff, int(unresolvedCount))
	return &resp, nil
}

func (s *Service) CreateItem(ctx context.Context, sessionID int64, req CreateItemRequest) (*ItemResponse, error) {
	var amount pgtype.Numeric
	if err := amount.Scan(req.Amount); err != nil {
		return nil, fmt.Errorf("invalid amount: %w", err)
	}

	item, err := s.queries.CreateReconciliationItem(ctx, db.CreateReconciliationItemParams{
		SessionID:   sessionID,
		Description: req.Description,
		Amount:      amount,
		ItemType:    req.ItemType,
	})
	if err != nil {
		return nil, fmt.Errorf("create item: %w", err)
	}

	resp := itemToResponse(item)
	return &resp, nil
}

func (s *Service) ListItems(ctx context.Context, sessionID int64) ([]ItemResponse, error) {
	items, err := s.queries.ListReconciliationItems(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}

	result := make([]ItemResponse, len(items))
	for i, item := range items {
		result[i] = itemToResponse(item)
	}
	return result, nil
}

func (s *Service) ResolveItem(ctx context.Context, itemID int64, userID int64, req ResolveItemRequest) (*ItemResponse, error) {
	item, err := s.queries.ResolveReconciliationItem(ctx, db.ResolveReconciliationItemParams{
		Resolution:      &req.Resolution,
		ResolutionRefID: req.ResolutionRefID,
		ResolvedBy:      &userID,
		ID:              itemID,
	})
	if err != nil {
		return nil, fmt.Errorf("resolve item: %w", err)
	}

	resp := itemToResponse(item)
	return &resp, nil
}

func (s *Service) DeleteItem(ctx context.Context, itemID int64) error {
	return s.queries.DeleteReconciliationItem(ctx, itemID)
}

// --- Helper functions ---

func numericToString(n pgtype.Numeric) string {
	if !n.Valid {
		return "0"
	}
	// Use big.Float for string conversion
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
	return val.Text('f', 2)
}

func subtractNumeric(a, b pgtype.Numeric) string {
	aFloat := numericToBigFloat(a)
	bFloat := numericToBigFloat(b)
	diff := new(big.Float).Sub(aFloat, bFloat)
	return diff.Text('f', 2)
}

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

func timestamptzToStringPtr(t pgtype.Timestamptz) *string {
	if !t.Valid {
		return nil
	}
	s := t.Time.Format(time.RFC3339)
	return &s
}

func sessionStateToString(b []byte) *string {
	if b == nil || len(b) == 0 {
		return nil
	}
	s := string(b)
	return &s
}

// --- Response mappers ---

func sessionToResponse(s db.ReconciliationSession, bankAccountName, bankName, diff string, unresolvedCount int) SessionResponse {
	return SessionResponse{
		ID:                s.ID,
		BankAccountID:     s.BankAccountID,
		BankAccountName:   bankAccountName,
		BankName:          bankName,
		PeriodStart:       dateToString(s.PeriodStart),
		PeriodEnd:         dateToString(s.PeriodEnd),
		BookBalance:       numericToString(s.BookBalance),
		BankBalance:       numericToString(s.BankBalance),
		BankBalanceSource: s.BankBalanceSource,
		Difference:        diff,
		Status:            s.Status,
		Notes:             s.Notes,
		SessionState:      sessionStateToString(s.SessionState),
		UnresolvedCount:   unresolvedCount,
		CreatedBy:         s.CreatedBy,
		CreatedAt:         timestamptzToString(s.CreatedAt),
		UpdatedAt:         timestamptzToString(s.UpdatedAt),
	}
}

func getSessionRowToResponse(r db.GetReconciliationSessionRow, diff string, unresolvedCount int) SessionResponse {
	return SessionResponse{
		ID:                r.ID,
		BankAccountID:     r.BankAccountID,
		BankAccountName:   r.BankAccountName,
		BankName:          r.BankName,
		PeriodStart:       dateToString(r.PeriodStart),
		PeriodEnd:         dateToString(r.PeriodEnd),
		BookBalance:       numericToString(r.BookBalance),
		BankBalance:       numericToString(r.BankBalance),
		BankBalanceSource: r.BankBalanceSource,
		Difference:        diff,
		Status:            r.Status,
		Notes:             r.Notes,
		SessionState:      sessionStateToString(r.SessionState),
		UnresolvedCount:   unresolvedCount,
		CreatedBy:         r.CreatedBy,
		CreatedAt:         timestamptzToString(r.CreatedAt),
		UpdatedAt:         timestamptzToString(r.UpdatedAt),
	}
}

func listSessionRowToResponse(r db.ListReconciliationSessionsRow, diff string, unresolvedCount int) SessionResponse {
	return SessionResponse{
		ID:                r.ID,
		BankAccountID:     r.BankAccountID,
		BankAccountName:   r.BankAccountName,
		BankName:          r.BankName,
		PeriodStart:       dateToString(r.PeriodStart),
		PeriodEnd:         dateToString(r.PeriodEnd),
		BookBalance:       numericToString(r.BookBalance),
		BankBalance:       numericToString(r.BankBalance),
		BankBalanceSource: r.BankBalanceSource,
		Difference:        diff,
		Status:            r.Status,
		Notes:             r.Notes,
		SessionState:      sessionStateToString(r.SessionState),
		UnresolvedCount:   unresolvedCount,
		CreatedBy:         r.CreatedBy,
		CreatedAt:         timestamptzToString(r.CreatedAt),
		UpdatedAt:         timestamptzToString(r.UpdatedAt),
	}
}

func updatedSessionToResponse(s db.ReconciliationSession, bankAccountName, bankName, diff string, unresolvedCount int) SessionResponse {
	return sessionToResponse(s, bankAccountName, bankName, diff, unresolvedCount)
}

func itemToResponse(item db.ReconciliationItem) ItemResponse {
	return ItemResponse{
		ID:              item.ID,
		SessionID:       item.SessionID,
		Description:     item.Description,
		Amount:          numericToString(item.Amount),
		ItemType:        item.ItemType,
		Resolution:      item.Resolution,
		ResolutionRefID: item.ResolutionRefID,
		ResolvedBy:      item.ResolvedBy,
		ResolvedAt:      timestamptzToStringPtr(item.ResolvedAt),
		CreatedAt:       timestamptzToString(item.CreatedAt),
	}
}
