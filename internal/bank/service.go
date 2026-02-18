package bank

import (
	"context"
	"errors"
	"fmt"

	db "gassbooks/internal/db/sqlc"
)

var (
	ErrCampuranWithCoA   = errors.New("campuran accounts cannot have a default CoA")
	ErrDedicatedNeedsCoA = errors.New("penerimaan/pengeluaran accounts require a default CoA")
	ErrNotFound          = errors.New("bank account not found")
)

type Service struct {
	queries *db.Queries
}

func NewService(queries *db.Queries) *Service {
	return &Service{queries: queries}
}

func validatePurposeCoA(purpose Purpose, defaultCoaID *int64) error {
	if purpose == PurposeCampuran && defaultCoaID != nil {
		return ErrCampuranWithCoA
	}
	if (purpose == PurposePenerimaan || purpose == PurposePengeluaran) && defaultCoaID == nil {
		return ErrDedicatedNeedsCoA
	}
	return nil
}

func (s *Service) List(ctx context.Context) ([]BankAccountResponse, error) {
	rows, err := s.queries.ListBankAccounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("list bank accounts: %w", err)
	}

	result := make([]BankAccountResponse, len(rows))
	for i, r := range rows {
		result[i] = listRowToResponse(r)
	}
	return result, nil
}

func (s *Service) Create(ctx context.Context, userID int64, req CreateBankAccountRequest) (*BankAccountResponse, error) {
	if err := validatePurposeCoA(req.Purpose, req.DefaultCoaID); err != nil {
		return nil, err
	}

	account, err := s.queries.CreateBankAccount(ctx, db.CreateBankAccountParams{
		Name:          req.Name,
		BankName:      string(req.BankName),
		AccountNumber: req.AccountNumber,
		AccountHolder: req.AccountHolder,
		Purpose:       string(req.Purpose),
		DefaultCoaID:  req.DefaultCoaID,
		CreatedBy:     &userID,
	})
	if err != nil {
		return nil, fmt.Errorf("create bank account: %w", err)
	}

	resp := bankAccountToResponse(account)
	return &resp, nil
}

func (s *Service) Update(ctx context.Context, id int64, req UpdateBankAccountRequest) (*BankAccountResponse, error) {
	if err := validatePurposeCoA(req.Purpose, req.DefaultCoaID); err != nil {
		return nil, err
	}

	account, err := s.queries.UpdateBankAccount(ctx, db.UpdateBankAccountParams{
		ID:            id,
		Name:          req.Name,
		BankName:      string(req.BankName),
		AccountNumber: req.AccountNumber,
		AccountHolder: req.AccountHolder,
		Purpose:       string(req.Purpose),
		DefaultCoaID:  req.DefaultCoaID,
	})
	if err != nil {
		return nil, fmt.Errorf("update bank account: %w", err)
	}

	resp := bankAccountToResponse(account)
	return &resp, nil
}

func (s *Service) Deactivate(ctx context.Context, id int64) error {
	return s.queries.DeactivateBankAccount(ctx, id)
}

func listRowToResponse(r db.ListBankAccountsRow) BankAccountResponse {
	return BankAccountResponse{
		ID:             r.ID,
		Name:           r.Name,
		BankName:       BankName(r.BankName),
		AccountNumber:  r.AccountNumber,
		AccountHolder:  r.AccountHolder,
		Purpose:        Purpose(r.Purpose),
		DefaultCoaID:   r.DefaultCoaID,
		DefaultCoaCode: r.DefaultCoaCode,
		DefaultCoaName: r.DefaultCoaName,
		IsActive:       r.IsActive,
	}
}

func bankAccountToResponse(a db.BankAccount) BankAccountResponse {
	return BankAccountResponse{
		ID:            a.ID,
		Name:          a.Name,
		BankName:      BankName(a.BankName),
		AccountNumber: a.AccountNumber,
		AccountHolder: a.AccountHolder,
		Purpose:       Purpose(a.Purpose),
		DefaultCoaID:  a.DefaultCoaID,
		IsActive:      a.IsActive,
	}
}
