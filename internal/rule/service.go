package rule

import (
	"context"
	"fmt"
	"strings"
	"time"

	db "gassbooks/internal/db/sqlc"
)

type Service struct {
	queries *db.Queries
}

func NewService(queries *db.Queries) *Service {
	return &Service{queries: queries}
}

func (s *Service) List(ctx context.Context) ([]RuleResponse, error) {
	rows, err := s.queries.ListRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("list rules: %w", err)
	}
	result := make([]RuleResponse, len(rows))
	for i, r := range rows {
		result[i] = listRowToResponse(r)
	}
	return result, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*RuleResponse, error) {
	r, err := s.queries.GetRuleByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get rule: %w", err)
	}
	resp := getRowToResponse(r)
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, req CreateRuleRequest) (*RuleResponse, error) {
	r, err := s.queries.CreateRule(ctx, db.CreateRuleParams{
		BankAccountID: req.BankAccountID,
		Direction:     req.Direction,
		Keyword:       req.Keyword,
		CoaID:         req.CoaID,
		Priority:      0,
	})
	if err != nil {
		return nil, fmt.Errorf("create rule: %w", err)
	}
	resp := mappingRuleToResponse(r)
	return &resp, nil
}

func (s *Service) Update(ctx context.Context, id int64, req UpdateRuleRequest) (*RuleResponse, error) {
	r, err := s.queries.UpdateRule(ctx, db.UpdateRuleParams{
		ID:            id,
		BankAccountID: req.BankAccountID,
		Direction:     req.Direction,
		Keyword:       req.Keyword,
		CoaID:         req.CoaID,
		Priority:      0,
	})
	if err != nil {
		return nil, fmt.Errorf("update rule: %w", err)
	}
	resp := mappingRuleToResponse(r)
	return &resp, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.queries.DeleteRule(ctx, id)
}

func (s *Service) ApplyRules(ctx context.Context, txn db.GetTransactionByIDRow) *MatchResult {
	rules, err := s.queries.GetMatchingRules(ctx, db.GetMatchingRulesParams{
		BankAccountID: txn.BankAccountID,
		Direction:     &txn.Direction,
	})
	if err != nil {
		return &MatchResult{Status: "no_match"}
	}

	var matches []db.GetMatchingRulesRow
	for _, rule := range rules {
		if rule.Keyword == nil || strings.Contains(
			strings.ToLower(txn.Description),
			strings.ToLower(*rule.Keyword),
		) {
			matches = append(matches, rule)
		}
	}

	switch len(matches) {
	case 0:
		return &MatchResult{Status: "no_match"}
	case 1:
		r := matchRowToResponse(matches[0])
		return &MatchResult{Status: "matched", Rule: &r}
	default:
		conflicts := make([]RuleResponse, len(matches))
		for i, m := range matches {
			conflicts[i] = matchRowToResponse(m)
		}
		return &MatchResult{Status: "conflict", ConflictRules: conflicts}
	}
}

func (s *Service) ApplyRulesToPending(ctx context.Context) (*ApplyRulesResult, error) {
	txns, err := s.queries.ListTransactionsByStatus(ctx, "pending")
	if err != nil {
		return nil, fmt.Errorf("list pending transactions: %w", err)
	}

	result := &ApplyRulesResult{}
	for _, txn := range txns {
		// Build a GetTransactionByIDRow from the ListTransactionsByStatusRow
		txnRow := db.GetTransactionByIDRow{
			ID:            txn.ID,
			BankAccountID: txn.BankAccountID,
			Description:   txn.Description,
			Direction:     txn.Direction,
		}
		match := s.ApplyRules(ctx, txnRow)
		switch match.Status {
		case "matched":
			source := "rule"
			err := s.queries.CategorizeTransaction(ctx, db.CategorizeTransactionParams{
				ID:                   txn.ID,
				CoaID:                &match.Rule.CoaID,
				CategorizationSource: &source,
				RuleID:               &match.Rule.ID,
				CategorizedBy:        nil,
			})
			if err == nil {
				result.AutoCategorized++
			}
		case "conflict":
			result.Conflicts++
		case "no_match":
			result.NoMatch++
		}
	}

	return result, nil
}

func listRowToResponse(r db.ListRulesRow) RuleResponse {
	return RuleResponse{
		ID:              r.ID,
		BankAccountID:   r.BankAccountID,
		BankAccountName: r.BankAccountName,
		Direction:       r.Direction,
		Keyword:         r.Keyword,
		CoaID:           r.CoaID,
		CoaCode:         r.CoaCode,
		CoaName:         r.CoaName,
		Priority:        r.Priority,
		CreatedAt:       r.CreatedAt.Time.Format(time.RFC3339),
	}
}

func getRowToResponse(r db.GetRuleByIDRow) RuleResponse {
	return RuleResponse{
		ID:              r.ID,
		BankAccountID:   r.BankAccountID,
		BankAccountName: r.BankAccountName,
		Direction:       r.Direction,
		Keyword:         r.Keyword,
		CoaID:           r.CoaID,
		CoaCode:         r.CoaCode,
		CoaName:         r.CoaName,
		Priority:        r.Priority,
		CreatedAt:       r.CreatedAt.Time.Format(time.RFC3339),
	}
}

func mappingRuleToResponse(r db.MappingRule) RuleResponse {
	return RuleResponse{
		ID:            r.ID,
		BankAccountID: r.BankAccountID,
		Direction:     r.Direction,
		Keyword:       r.Keyword,
		CoaID:         r.CoaID,
		Priority:      r.Priority,
		CreatedAt:     r.CreatedAt.Time.Format(time.RFC3339),
	}
}

func matchRowToResponse(r db.GetMatchingRulesRow) RuleResponse {
	return RuleResponse{
		ID:            r.ID,
		BankAccountID: r.BankAccountID,
		Direction:     r.Direction,
		Keyword:       r.Keyword,
		CoaID:         r.CoaID,
		CoaCode:       r.CoaCode,
		CoaName:       r.CoaName,
		Priority:      r.Priority,
		CreatedAt:     r.CreatedAt.Time.Format(time.RFC3339),
	}
}
