package categorization

// CategorySuggestion is what the LLM returns per transaction.
type CategorySuggestion struct {
	TransactionID int64  `json:"transaction_id"`
	CoaCode       string `json:"coa_code"`
	Confidence    int    `json:"confidence"` // 0-100 verbalized
	Reasoning     string `json:"reasoning"`
}

// BatchResponse is the structured output schema from Claude.
type BatchResponse struct {
	Suggestions []CategorySuggestion `json:"suggestions"`
}

// CorrectionExample for few-shot prompting.
type CorrectionExample struct {
	Description    string
	Amount         string
	Direction      string
	CoaCode        string
	CoaName        string
	TextSimilarity float64
}

// TransactionForAI is the data sent to the LLM.
type TransactionForAI struct {
	ID              int64
	BankAccountID   int64
	Description     string
	Amount          string
	Direction       string
	Date            string
	BankAccountName string
	BankName        string
	Purpose         string
}

// CoaForPrompt is an active leaf account included in the prompt.
type CoaForPrompt struct {
	Code string
	Name string
	Type string
}

// CategorizeBatchRequest from the frontend.
type CategorizeBatchRequest struct {
	// Empty -- triggers categorization of all uncategorized transactions
}

// CorrectSuggestionRequest from the frontend when user overrides AI.
type CorrectSuggestionRequest struct {
	CoaID int64 `json:"coa_id" binding:"required"`
}

// BatchApproveRequest from the frontend.
type BatchApproveRequest struct {
	IDs                 []int64 `json:"ids"`
	ConfidenceThreshold *int    `json:"confidence_threshold"` // optional, filter by threshold
}

// AcceptRuleSuggestionRequest from the frontend.
type AcceptRuleSuggestionRequest struct {
	// Accepting creates a mapping_rules entry from the suggestion
}

// SuggestionResponse returned to frontend for a single transaction.
type SuggestionResponse struct {
	TransactionID    int64   `json:"transaction_id"`
	Description      string  `json:"description"`
	Amount           string  `json:"amount"`
	Direction        string  `json:"direction"`
	Date             string  `json:"date"`
	BankAccountName  string  `json:"bank_account_name"`
	Status           string  `json:"status"`
	SuggestedCoaID   *int64  `json:"suggested_coa_id"`
	SuggestedCoaCode *string `json:"suggested_coa_code"`
	SuggestedCoaName *string `json:"suggested_coa_name"`
	AIConfidence     *int32  `json:"ai_confidence"`
	AIReasoning      *string `json:"ai_reasoning"`
	SuggestionSource *string `json:"suggestion_source"`
	AssignedCoaID    *int64  `json:"assigned_coa_id"`
	AssignedCoaCode  *string `json:"assigned_coa_code"`
	AssignedCoaName  *string `json:"assigned_coa_name"`
}

// RuleSuggestionResponse for the frontend.
type RuleSuggestionResponse struct {
	ID               int64   `json:"id"`
	BankAccountName  string  `json:"bank_account_name"`
	Direction        *string `json:"direction"`
	KeywordPattern   string  `json:"keyword_pattern"`
	SuggestedCoaCode string  `json:"suggested_coa_code"`
	SuggestedCoaName string  `json:"suggested_coa_name"`
	CorrectionCount  int32   `json:"correction_count"`
	Status           string  `json:"status"`
}

// CategorizationResult returned after batch categorization.
type CategorizationResult struct {
	TotalProcessed int `json:"total_processed"`
	TotalSuggested int `json:"total_suggested"`
	TotalUnsure    int `json:"total_unsure"`
	TotalFailed    int `json:"total_failed"`
	BatchesUsed    int `json:"batches_used"`
}
