package coa

// AccountType represents the double-entry type of an account
type AccountType string

const (
	TypeAsset     AccountType = "asset"
	TypeLiability AccountType = "liability"
	TypeEquity    AccountType = "equity"
	TypeRevenue   AccountType = "revenue"
	TypeExpense   AccountType = "expense"
)

// DefaultNormalBalance returns 'debit' for asset/expense, 'credit' for liability/equity/revenue
func DefaultNormalBalance(t AccountType) string {
	switch t {
	case TypeAsset, TypeExpense:
		return "debit"
	default:
		return "credit"
	}
}

type CreateAccountRequest struct {
	Code        string      `json:"code" binding:"required,max=10"`
	Name        string      `json:"name" binding:"required,max=255"`
	Type        AccountType `json:"type" binding:"required,oneof=asset liability equity revenue expense"`
	ParentID    *int64      `json:"parent_id"`
	Description *string     `json:"description"`
}

type UpdateAccountRequest struct {
	Name        string  `json:"name" binding:"required,max=255"`
	Description *string `json:"description"`
}

type AccountResponse struct {
	ID            int64       `json:"id"`
	Code          string      `json:"code"`
	Name          string      `json:"name"`
	Type          AccountType `json:"type"`
	NormalBalance string      `json:"normal_balance"`
	ParentID      *int64      `json:"parent_id"`
	Depth         int32       `json:"depth"`
	IsLeaf        bool        `json:"is_leaf"`
	IsActive      bool        `json:"is_active"`
	Description   *string     `json:"description"`
}
