-- name: CreateCorrection :one
-- Store a user correction when they override an AI suggestion
INSERT INTO ai_corrections (
    raw_transaction_id, bank_account_id, original_description,
    amount, direction, original_coa_id, corrected_coa_id, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: CreateRuleSuggestion :one
-- Create a rule suggestion when correction threshold is met
INSERT INTO ai_rule_suggestions (
    bank_account_id, direction, keyword_pattern,
    suggested_coa_id, correction_count
) VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetPendingRuleSuggestion :one
-- Check if a pending rule suggestion already exists for this pattern
SELECT *
FROM ai_rule_suggestions
WHERE bank_account_id = $1
  AND suggested_coa_id = $2
  AND status = 'pending'
LIMIT 1;

-- name: UpdateRuleSuggestionCount :exec
-- Update the correction count on an existing rule suggestion
UPDATE ai_rule_suggestions
SET correction_count = $2
WHERE id = $1;

-- name: ListPendingRuleSuggestions :many
-- List all pending rule suggestions for the UI
SELECT
    rs.id,
    rs.bank_account_id,
    rs.direction,
    rs.keyword_pattern,
    rs.suggested_coa_id,
    rs.correction_count,
    rs.status,
    rs.created_at,
    ba.name AS bank_account_name,
    a.code AS suggested_coa_code,
    a.name AS suggested_coa_name
FROM ai_rule_suggestions rs
JOIN bank_accounts ba ON ba.id = rs.bank_account_id
JOIN accounts a ON a.id = rs.suggested_coa_id
WHERE rs.status = 'pending'
ORDER BY rs.correction_count DESC;

-- name: AcceptRuleSuggestion :exec
-- Accept a rule suggestion (user confirms creating the permanent rule)
UPDATE ai_rule_suggestions
SET status = 'accepted',
    resolved_at = NOW(),
    resolved_by = $2
WHERE id = $1 AND status = 'pending';

-- name: DismissRuleSuggestion :exec
-- Dismiss a rule suggestion (user decides not to create the rule)
UPDATE ai_rule_suggestions
SET status = 'dismissed',
    resolved_at = NOW(),
    resolved_by = $2
WHERE id = $1 AND status = 'pending';
