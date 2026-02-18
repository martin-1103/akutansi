package coa

import (
	"context"
	"errors"
	"fmt"
	"strings"

	db "gassbooks/internal/db/sqlc"
)

var (
	ErrCodeExists  = errors.New("account code already exists")
	ErrInvalidCode = errors.New("child code must start with parent code")
	ErrMaxDepth    = errors.New("maximum hierarchy depth (3) reached")
	ErrHasChildren = errors.New("cannot deactivate account with active children")
	ErrNotFound    = errors.New("account not found")
)

type Service struct {
	queries *db.Queries
}

func NewService(queries *db.Queries) *Service {
	return &Service{queries: queries}
}

func (s *Service) ListTree(ctx context.Context) ([]AccountResponse, error) {
	accounts, err := s.queries.GetCoaTree(ctx)
	if err != nil {
		return nil, fmt.Errorf("list coa tree: %w", err)
	}

	result := make([]AccountResponse, len(accounts))
	for i, a := range accounts {
		result[i] = treeRowToResponse(a)
	}
	return result, nil
}

func (s *Service) Create(ctx context.Context, userID int64, req CreateAccountRequest) (*AccountResponse, error) {
	// Check code uniqueness
	existing, err := s.queries.GetAccountByCode(ctx, req.Code)
	if err == nil && existing.ID > 0 {
		return nil, ErrCodeExists
	}

	depth := int32(0)
	isLeaf := true

	if req.ParentID != nil {
		parent, err := s.queries.GetAccountByID(ctx, *req.ParentID)
		if err != nil {
			return nil, ErrNotFound
		}
		if parent.Depth >= 3 {
			return nil, ErrMaxDepth
		}
		if !strings.HasPrefix(req.Code, parent.Code) {
			return nil, ErrInvalidCode
		}
		depth = parent.Depth + 1
	}

	normalBalance := DefaultNormalBalance(req.Type)

	account, err := s.queries.CreateAccount(ctx, db.CreateAccountParams{
		Code:          req.Code,
		Name:          req.Name,
		Type:          string(req.Type),
		NormalBalance: normalBalance,
		ParentID:      req.ParentID,
		Depth:         depth,
		IsLeaf:        isLeaf,
		Description:   req.Description,
		CreatedBy:     &userID,
	})
	if err != nil {
		return nil, fmt.Errorf("create account: %w", err)
	}

	resp := accountToResponse(account)
	return &resp, nil
}

func (s *Service) Update(ctx context.Context, id int64, req UpdateAccountRequest) (*AccountResponse, error) {
	account, err := s.queries.UpdateAccount(ctx, db.UpdateAccountParams{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return nil, fmt.Errorf("update account: %w", err)
	}

	resp := accountToResponse(account)
	return &resp, nil
}

func (s *Service) Deactivate(ctx context.Context, id int64) error {
	// Check for active children — GetAccountChildren takes *int64
	children, err := s.queries.GetAccountChildren(ctx, &id)
	if err != nil {
		return fmt.Errorf("check children: %w", err)
	}
	if len(children) > 0 {
		// Check if any child is active
		for _, childID := range children {
			child, err := s.queries.GetAccountByID(ctx, childID)
			if err != nil {
				continue
			}
			if child.IsActive {
				return ErrHasChildren
			}
		}
	}

	return s.queries.DeactivateAccount(ctx, id)
}

// treeRowToResponse converts GetCoaTreeRow to AccountResponse
func treeRowToResponse(a db.GetCoaTreeRow) AccountResponse {
	return AccountResponse{
		ID:            a.ID,
		Code:          a.Code,
		Name:          a.Name,
		Type:          AccountType(a.Type),
		NormalBalance: a.NormalBalance,
		ParentID:      a.ParentID,
		Depth:         a.Depth,
		IsLeaf:        a.IsLeaf,
		IsActive:      a.IsActive,
		Description:   a.Description,
	}
}

// accountToResponse converts Account (from CREATE/UPDATE RETURNING *) to AccountResponse
func accountToResponse(a db.Account) AccountResponse {
	return AccountResponse{
		ID:            a.ID,
		Code:          a.Code,
		Name:          a.Name,
		Type:          AccountType(a.Type),
		NormalBalance: a.NormalBalance,
		ParentID:      a.ParentID,
		Depth:         a.Depth,
		IsLeaf:        a.IsLeaf,
		IsActive:      a.IsActive,
		Description:   a.Description,
	}
}
