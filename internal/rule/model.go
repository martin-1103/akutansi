package rule

type RuleResponse struct {
	ID              int64   `json:"id"`
	BankAccountID   int64   `json:"bank_account_id"`
	BankAccountName string  `json:"bank_account_name"`
	Direction       *string `json:"direction,omitempty"`
	Keyword         *string `json:"keyword,omitempty"`
	CoaID           int64   `json:"coa_id"`
	CoaCode         string  `json:"coa_code"`
	CoaName         string  `json:"coa_name"`
	Priority        int32   `json:"priority"`
	CreatedAt       string  `json:"created_at"`
}

type CreateRuleRequest struct {
	BankAccountID int64   `json:"bank_account_id" binding:"required"`
	Direction     *string `json:"direction"`
	Keyword       *string `json:"keyword"`
	CoaID         int64   `json:"coa_id" binding:"required"`
}

type UpdateRuleRequest struct {
	BankAccountID int64   `json:"bank_account_id" binding:"required"`
	Direction     *string `json:"direction"`
	Keyword       *string `json:"keyword"`
	CoaID         int64   `json:"coa_id" binding:"required"`
}

type MatchResult struct {
	Status        string         `json:"status"`
	Rule          *RuleResponse  `json:"rule,omitempty"`
	ConflictRules []RuleResponse `json:"conflict_rules,omitempty"`
}

type ApplyRulesResult struct {
	AutoCategorized int `json:"auto_categorized"`
	Conflicts       int `json:"conflicts"`
	NoMatch         int `json:"no_match"`
}
