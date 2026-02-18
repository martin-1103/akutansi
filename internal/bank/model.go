package bank

type BankName string

const (
	BankBCA     BankName = "BCA"
	BankMandiri BankName = "Mandiri"
	BankBNI     BankName = "BNI"
	BankBRI     BankName = "BRI"
)

type Purpose string

const (
	PurposePenerimaan  Purpose = "penerimaan"
	PurposePengeluaran Purpose = "pengeluaran"
	PurposeCampuran    Purpose = "campuran"
)

type CreateBankAccountRequest struct {
	Name          string   `json:"name" binding:"required,max=255"`
	BankName      BankName `json:"bank_name" binding:"required,oneof=BCA Mandiri BNI BRI"`
	AccountNumber string   `json:"account_number" binding:"required,max=50"`
	AccountHolder string   `json:"account_holder" binding:"required,max=255"`
	Purpose       Purpose  `json:"purpose" binding:"required,oneof=penerimaan pengeluaran campuran"`
	DefaultCoaID  *int64   `json:"default_coa_id"`
}

type UpdateBankAccountRequest struct {
	Name          string   `json:"name" binding:"required,max=255"`
	BankName      BankName `json:"bank_name" binding:"required,oneof=BCA Mandiri BNI BRI"`
	AccountNumber string   `json:"account_number" binding:"required,max=50"`
	AccountHolder string   `json:"account_holder" binding:"required,max=255"`
	Purpose       Purpose  `json:"purpose" binding:"required,oneof=penerimaan pengeluaran campuran"`
	DefaultCoaID  *int64   `json:"default_coa_id"`
}

type BankAccountResponse struct {
	ID             int64    `json:"id"`
	Name           string   `json:"name"`
	BankName       BankName `json:"bank_name"`
	AccountNumber  string   `json:"account_number"`
	AccountHolder  string   `json:"account_holder"`
	Purpose        Purpose  `json:"purpose"`
	DefaultCoaID   *int64   `json:"default_coa_id,omitempty"`
	DefaultCoaCode *string  `json:"default_coa_code,omitempty"`
	DefaultCoaName *string  `json:"default_coa_name,omitempty"`
	IsActive       bool     `json:"is_active"`
}
