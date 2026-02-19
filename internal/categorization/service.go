package categorization

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "gassbooks/internal/db/sqlc"
)

const (
	// BatchSize is the number of transactions per LLM call.
	BatchSize = 15
	// RuleSuggestionThreshold is the minimum corrections before suggesting a rule.
	RuleSuggestionThreshold = 3
	// BatchDelay is the delay between API calls to avoid rate limiting.
	BatchDelay = 500 * time.Millisecond
)

// Service orchestrates AI categorization.
type Service struct {
	queries *db.Queries
	pool    *pgxpool.Pool
	client  *AnthropicClient
}

// NewService creates a new categorization service.
func NewService(queries *db.Queries, pool *pgxpool.Pool, apiKey string) *Service {
	return &Service{
		queries: queries,
		pool:    pool,
		client:  NewAnthropicClient(apiKey),
	}
}

// CategorizeBatch fetches uncategorized transactions, calls Claude in batches,
// validates CoA codes, and stores suggestions.
func (s *Service) CategorizeBatch(ctx context.Context) (*CategorizationResult, error) {
	result := &CategorizationResult{}

	// Fetch uncategorized transactions
	uncategorized, err := s.queries.ListUncategorizedTransactions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list uncategorized: %w", err)
	}
	if len(uncategorized) == 0 {
		return result, nil
	}
	result.TotalProcessed = len(uncategorized)

	// Fetch active leaf accounts for CoA list and validation
	leafAccounts, err := s.queries.ListActiveLeafAccounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("list leaf accounts: %w", err)
	}

	// Build CoA lookup map (code -> ID) and prompt list
	coaMap := make(map[string]int64, len(leafAccounts))
	coaList := make([]CoaForPrompt, 0, len(leafAccounts))
	for _, a := range leafAccounts {
		coaMap[a.Code] = a.ID
		coaList = append(coaList, CoaForPrompt{
			Code: a.Code,
			Name: a.Name,
			Type: a.Type,
		})
	}
	coaListText := BuildCoaListText(coaList)

	// Convert uncategorized transactions to TransactionForAI
	txList := make([]TransactionForAI, 0, len(uncategorized))
	for _, u := range uncategorized {
		txList = append(txList, TransactionForAI{
			ID:              u.ID,
			BankAccountID:   u.BankAccountID,
			Description:     u.Description,
			Amount:          u.Amount,
			Direction:       u.Direction,
			Date:            u.TransactionDate.Time.Format("2006-01-02"),
			BankAccountName: u.BankAccountName,
			BankName:        u.BankName,
			Purpose:         u.Purpose,
		})
	}

	// Split into batches
	batches := splitBatches(txList, BatchSize)
	result.BatchesUsed = len(batches)

	for i, batch := range batches {
		if i > 0 {
			time.Sleep(BatchDelay)
		}

		// Get few-shot examples from correction history for the first transaction in the batch
		fewShotText := s.buildFewShotForBatch(ctx, batch)

		// Build user prompt
		userPrompt := BuildBatchPrompt(batch, coaListText, fewShotText)

		// Call Claude
		resp, err := s.client.Categorize(ctx, coaListText, userPrompt)
		if err != nil {
			log.Printf("[categorization] batch %d/%d Claude error: %v", i+1, len(batches), err)
			result.TotalFailed += len(batch)
			continue
		}

		// Process suggestions
		for _, suggestion := range resp.Suggestions {
			coaID, valid := coaMap[suggestion.CoaCode]
			if !valid {
				// Invalid CoA code returned by LLM
				log.Printf("[categorization] invalid CoA code %q for transaction %d", suggestion.CoaCode, suggestion.TransactionID)
				confidence := int32(0)
				reasoning := "Invalid CoA code returned by AI"
				err := s.queries.SetAISuggestion(ctx, db.SetAISuggestionParams{
					ID:             suggestion.TransactionID,
					SuggestedCoaID: nil,
					AiConfidence:   &confidence,
					AiReasoning:    &reasoning,
				})
				if err != nil {
					log.Printf("[categorization] store unsure suggestion for tx %d: %v", suggestion.TransactionID, err)
				}
				result.TotalUnsure++
				continue
			}

			confidence := int32(suggestion.Confidence)
			reasoning := suggestion.Reasoning
			err := s.queries.SetAISuggestion(ctx, db.SetAISuggestionParams{
				ID:             suggestion.TransactionID,
				SuggestedCoaID: &coaID,
				AiConfidence:   &confidence,
				AiReasoning:    &reasoning,
			})
			if err != nil {
				log.Printf("[categorization] store suggestion for tx %d: %v", suggestion.TransactionID, err)
				result.TotalFailed++
				continue
			}

			if confidence < 30 {
				result.TotalUnsure++
			} else {
				result.TotalSuggested++
			}
		}
	}

	return result, nil
}

// buildFewShotForBatch retrieves few-shot examples relevant to the batch.
// Uses the first transaction's metadata to find similar corrections.
func (s *Service) buildFewShotForBatch(ctx context.Context, batch []TransactionForAI) string {
	if len(batch) == 0 {
		return ""
	}

	// Use the first transaction to query for similar corrections
	tx := batch[0]

	// Parse amount to pgtype.Numeric for the query
	var amount pgtype.Numeric
	if err := amount.Scan(tx.Amount); err != nil {
		return ""
	}

	corrections, err := s.queries.FindSimilarCorrections(ctx, db.FindSimilarCorrectionsParams{
		Description:   tx.Description,
		BankAccountID: tx.BankAccountID,
		Direction:     tx.Direction,
		Amount:        amount,
	})
	if err != nil {
		log.Printf("[categorization] find similar corrections: %v", err)
		return ""
	}

	examples := make([]CorrectionExample, 0, len(corrections))
	for _, c := range corrections {
		examples = append(examples, CorrectionExample{
			Description:    c.OriginalDescription,
			Amount:         c.Amount,
			Direction:      c.Direction,
			CoaCode:        c.CorrectedCoaCode,
			CoaName:        c.CorrectedCoaName,
			TextSimilarity: c.TextSim,
		})
	}

	return BuildFewShotText(examples)
}

// GetSuggestions lists all transactions that have AI suggestions.
func (s *Service) GetSuggestions(ctx context.Context) ([]SuggestionResponse, error) {
	rows, err := s.queries.ListTransactionsWithSuggestions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list suggestions: %w", err)
	}
	return convertSuggestionRows(rows), nil
}

// GetSuggestionsAboveThreshold lists transactions with AI suggestions above a confidence threshold.
func (s *Service) GetSuggestionsAboveThreshold(ctx context.Context, threshold int) ([]SuggestionResponse, error) {
	t := int32(threshold)
	rows, err := s.queries.ListTransactionsAboveConfidence(ctx, &t)
	if err != nil {
		return nil, fmt.Errorf("list above threshold: %w", err)
	}
	return convertAboveConfidenceRows(rows), nil
}

// AcceptSuggestion accepts an AI suggestion for a single transaction.
func (s *Service) AcceptSuggestion(ctx context.Context, transactionID int64, userID int64) error {
	return s.queries.AcceptAISuggestion(ctx, db.AcceptAISuggestionParams{
		ID:            transactionID,
		CategorizedBy: &userID,
	})
}

// BatchAcceptSuggestions accepts AI suggestions for multiple transactions.
func (s *Service) BatchAcceptSuggestions(ctx context.Context, ids []int64, userID int64) error {
	return s.queries.BulkAcceptAISuggestions(ctx, db.BulkAcceptAISuggestionsParams{
		CategorizedBy: &userID,
		Ids:           ids,
	})
}

// CorrectSuggestion stores a user correction and checks for rule suggestion threshold.
func (s *Service) CorrectSuggestion(ctx context.Context, transactionID int64, correctedCoaID int64, userID int64) (*RuleSuggestionResponse, error) {
	// Fetch the transaction with its current suggestion
	tx, err := s.queries.GetTransactionWithSuggestion(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}

	// Parse amount string to pgtype.Numeric
	var amount pgtype.Numeric
	if err := amount.Scan(tx.Amount); err != nil {
		return nil, fmt.Errorf("parse amount: %w", err)
	}

	// Store the correction
	_, err = s.queries.CreateCorrection(ctx, db.CreateCorrectionParams{
		RawTransactionID:    transactionID,
		BankAccountID:       tx.BankAccountID,
		OriginalDescription: tx.Description,
		Amount:              amount,
		Direction:           tx.Direction,
		OriginalCoaID:       tx.SuggestedCoaID,
		CorrectedCoaID:      correctedCoaID,
		CreatedBy:           userID,
	})
	if err != nil {
		return nil, fmt.Errorf("create correction: %w", err)
	}

	// Clear the AI suggestion
	if err := s.queries.ClearAISuggestion(ctx, transactionID); err != nil {
		log.Printf("[categorization] clear AI suggestion for tx %d: %v", transactionID, err)
	}

	// Check if rule suggestion threshold is met
	return s.checkRuleSuggestion(ctx, tx.BankAccountID, tx.Direction, correctedCoaID, tx.Description)
}

// checkRuleSuggestion checks if correction patterns warrant a rule suggestion.
func (s *Service) checkRuleSuggestion(ctx context.Context, bankAccountID int64, direction string, correctedCoaID int64, description string) (*RuleSuggestionResponse, error) {
	count, err := s.queries.CountSimilarCorrections(ctx, db.CountSimilarCorrectionsParams{
		BankAccountID:  bankAccountID,
		Direction:      direction,
		CorrectedCoaID: correctedCoaID,
		Description:    description,
	})
	if err != nil {
		return nil, fmt.Errorf("count similar corrections: %w", err)
	}

	if count < RuleSuggestionThreshold {
		return nil, nil
	}

	// Check if pending rule suggestion already exists
	existing, err := s.queries.GetPendingRuleSuggestion(ctx, db.GetPendingRuleSuggestionParams{
		BankAccountID:  bankAccountID,
		SuggestedCoaID: correctedCoaID,
	})
	if err == nil && existing.ID > 0 {
		// Update count on existing suggestion
		_ = s.queries.UpdateRuleSuggestionCount(ctx, db.UpdateRuleSuggestionCountParams{
			ID:              existing.ID,
			CorrectionCount: int32(count),
		})
		return nil, nil
	}

	// Extract keyword from description
	keyword := extractKeyword(description)

	// Create new rule suggestion
	dirPtr := &direction
	rs, err := s.queries.CreateRuleSuggestion(ctx, db.CreateRuleSuggestionParams{
		BankAccountID:   bankAccountID,
		Direction:       dirPtr,
		KeywordPattern:  keyword,
		SuggestedCoaID:  correctedCoaID,
		CorrectionCount: int32(count),
	})
	if err != nil {
		return nil, fmt.Errorf("create rule suggestion: %w", err)
	}

	// Fetch CoA details for the response
	coa, err := s.queries.GetAccountByID(ctx, correctedCoaID)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}

	// Fetch bank account name
	ba, err := s.queries.GetBankAccountByID(ctx, bankAccountID)
	if err != nil {
		return nil, fmt.Errorf("get bank account: %w", err)
	}

	return &RuleSuggestionResponse{
		ID:               rs.ID,
		BankAccountName:  ba.Name,
		Direction:        dirPtr,
		KeywordPattern:   keyword,
		SuggestedCoaCode: coa.Code,
		SuggestedCoaName: coa.Name,
		CorrectionCount:  int32(count),
		Status:           rs.Status,
	}, nil
}

// ListRuleSuggestions returns all pending rule suggestions.
func (s *Service) ListRuleSuggestions(ctx context.Context) ([]RuleSuggestionResponse, error) {
	rows, err := s.queries.ListPendingRuleSuggestions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list rule suggestions: %w", err)
	}

	result := make([]RuleSuggestionResponse, 0, len(rows))
	for _, r := range rows {
		result = append(result, RuleSuggestionResponse{
			ID:               r.ID,
			BankAccountName:  r.BankAccountName,
			Direction:        r.Direction,
			KeywordPattern:   r.KeywordPattern,
			SuggestedCoaCode: r.SuggestedCoaCode,
			SuggestedCoaName: r.SuggestedCoaName,
			CorrectionCount:  r.CorrectionCount,
			Status:           r.Status,
		})
	}
	return result, nil
}

// AcceptRuleSuggestion accepts a rule suggestion and creates a mapping rule.
func (s *Service) AcceptRuleSuggestion(ctx context.Context, suggestionID int64, userID int64) error {
	// Fetch the rule suggestion
	suggestions, err := s.queries.ListPendingRuleSuggestions(ctx)
	if err != nil {
		return fmt.Errorf("list rule suggestions: %w", err)
	}

	var found *db.ListPendingRuleSuggestionsRow
	for i := range suggestions {
		if suggestions[i].ID == suggestionID {
			found = &suggestions[i]
			break
		}
	}
	if found == nil {
		return errors.New("rule suggestion not found or not pending")
	}

	// Create a mapping rule from the suggestion
	keyword := found.KeywordPattern
	_, err = s.queries.CreateRule(ctx, db.CreateRuleParams{
		BankAccountID: found.BankAccountID,
		Direction:     found.Direction,
		Keyword:       &keyword,
		CoaID:         found.SuggestedCoaID,
		Priority:      10, // Default priority for AI-suggested rules
	})
	if err != nil {
		return fmt.Errorf("create rule: %w", err)
	}

	// Mark suggestion as accepted
	return s.queries.AcceptRuleSuggestion(ctx, db.AcceptRuleSuggestionParams{
		ID:         suggestionID,
		ResolvedBy: &userID,
	})
}

// DismissRuleSuggestion dismisses a rule suggestion.
func (s *Service) DismissRuleSuggestion(ctx context.Context, suggestionID int64, userID int64) error {
	return s.queries.DismissRuleSuggestion(ctx, db.DismissRuleSuggestionParams{
		ID:         suggestionID,
		ResolvedBy: &userID,
	})
}

// splitBatches divides a slice into chunks of the given size.
func splitBatches(items []TransactionForAI, size int) [][]TransactionForAI {
	var batches [][]TransactionForAI
	for i := 0; i < len(items); i += size {
		end := i + size
		if end > len(items) {
			end = len(items)
		}
		batches = append(batches, items[i:end])
	}
	return batches
}

// nonAlphaNum matches non-alphanumeric characters (except spaces).
var nonAlphaNum = regexp.MustCompile(`[^a-zA-Z0-9 ]`)

// extractKeyword pulls the first significant word from a transaction description.
// Strips common filler words (transfer, from, to, etc.) and returns the first
// remaining word that is at least 3 characters long.
func extractKeyword(description string) string {
	cleaned := nonAlphaNum.ReplaceAllString(description, " ")
	cleaned = strings.ToUpper(strings.TrimSpace(cleaned))
	words := strings.Fields(cleaned)

	stopWords := map[string]bool{
		"TRANSFER": true, "TRSF": true, "FROM": true, "TO": true,
		"CR": true, "DB": true, "KE": true, "DARI": true,
		"BI": true, "FAST": true, "BIF": true,
	}

	for _, w := range words {
		if len(w) >= 3 && !stopWords[w] {
			return w
		}
	}
	// Fallback: return the full description truncated
	if len(cleaned) > 50 {
		return cleaned[:50]
	}
	return cleaned
}

// convertSuggestionRows converts sqlc rows to SuggestionResponse.
func convertSuggestionRows(rows []db.ListTransactionsWithSuggestionsRow) []SuggestionResponse {
	result := make([]SuggestionResponse, 0, len(rows))
	for _, r := range rows {
		result = append(result, SuggestionResponse{
			TransactionID:    r.ID,
			Description:      r.Description,
			Amount:           r.Amount,
			Direction:        r.Direction,
			Date:             r.TransactionDate.Time.Format("2006-01-02"),
			BankAccountName:  r.BankAccountName,
			Status:           r.Status,
			SuggestedCoaID:   r.SuggestedCoaID,
			SuggestedCoaCode: r.SuggestedCoaCode,
			SuggestedCoaName: r.SuggestedCoaName,
			AIConfidence:     r.AiConfidence,
			AIReasoning:      r.AiReasoning,
			SuggestionSource: r.SuggestionSource,
			AssignedCoaID:    r.CoaID,
			AssignedCoaCode:  r.AssignedCoaCode,
			AssignedCoaName:  r.AssignedCoaName,
		})
	}
	return result
}

// convertAboveConfidenceRows converts sqlc rows to SuggestionResponse.
func convertAboveConfidenceRows(rows []db.ListTransactionsAboveConfidenceRow) []SuggestionResponse {
	result := make([]SuggestionResponse, 0, len(rows))
	for _, r := range rows {
		result = append(result, SuggestionResponse{
			TransactionID:    r.ID,
			Description:      r.Description,
			Amount:           r.Amount,
			Direction:        r.Direction,
			Date:             r.TransactionDate.Time.Format("2006-01-02"),
			BankAccountName:  r.BankAccountName,
			Status:           r.Status,
			SuggestedCoaID:   r.SuggestedCoaID,
			SuggestedCoaCode: r.SuggestedCoaCode,
			SuggestedCoaName: r.SuggestedCoaName,
			AIConfidence:     r.AiConfidence,
			SuggestionSource: r.SuggestionSource,
		})
	}
	return result
}
