-- name: ListUncategorizedTransactions :many
-- Fetch transactions that need AI categorization (pending status, no suggestion_source yet)
SELECT
    rt.id,
    rt.bank_account_id,
    rt.transaction_date,
    rt.description,
    rt.amount::text AS amount,
    rt.direction,
    rt.status,
    ba.name AS bank_account_name,
    ba.bank_name,
    ba.purpose
FROM raw_transactions rt
JOIN bank_accounts ba ON ba.id = rt.bank_account_id
WHERE rt.status = 'pending'
  AND rt.suggestion_source IS NULL
ORDER BY rt.transaction_date DESC, rt.id DESC;

-- name: SetAISuggestion :exec
-- Store AI suggestion on a single transaction
UPDATE raw_transactions
SET suggested_coa_id = $2,
    ai_confidence = $3,
    ai_reasoning = $4,
    suggestion_source = 'ai'
WHERE id = $1;

-- name: BulkSetAISuggestion :exec
-- Set AI suggestion for a batch (called per-transaction in a loop, not true bulk)
UPDATE raw_transactions
SET suggested_coa_id = $2,
    ai_confidence = $3,
    ai_reasoning = $4,
    suggestion_source = 'ai'
WHERE id = $1
  AND suggestion_source IS NULL;

-- name: GetTransactionWithSuggestion :one
-- Fetch a single transaction with its AI suggestion details
SELECT
    rt.id,
    rt.bank_account_id,
    rt.transaction_date,
    rt.description,
    rt.amount::text AS amount,
    rt.direction,
    rt.balance_after::text AS balance_after,
    rt.status,
    rt.suggested_coa_id,
    rt.ai_confidence,
    rt.ai_reasoning,
    rt.suggestion_source,
    rt.coa_id,
    ba.name AS bank_account_name,
    ba.bank_name,
    ba.purpose,
    sa.code AS suggested_coa_code,
    sa.name AS suggested_coa_name,
    ca.code AS assigned_coa_code,
    ca.name AS assigned_coa_name
FROM raw_transactions rt
JOIN bank_accounts ba ON ba.id = rt.bank_account_id
LEFT JOIN accounts sa ON sa.id = rt.suggested_coa_id
LEFT JOIN accounts ca ON ca.id = rt.coa_id
WHERE rt.id = $1;

-- name: ListTransactionsWithSuggestions :many
-- List transactions that have AI suggestions (for the confidence UI)
SELECT
    rt.id,
    rt.bank_account_id,
    rt.transaction_date,
    rt.description,
    rt.amount::text AS amount,
    rt.direction,
    rt.status,
    rt.suggested_coa_id,
    rt.ai_confidence,
    rt.ai_reasoning,
    rt.suggestion_source,
    rt.coa_id,
    ba.name AS bank_account_name,
    ba.bank_name,
    ba.purpose,
    sa.code AS suggested_coa_code,
    sa.name AS suggested_coa_name,
    ca.code AS assigned_coa_code,
    ca.name AS assigned_coa_name
FROM raw_transactions rt
JOIN bank_accounts ba ON ba.id = rt.bank_account_id
LEFT JOIN accounts sa ON sa.id = rt.suggested_coa_id
LEFT JOIN accounts ca ON ca.id = rt.coa_id
WHERE rt.suggestion_source IS NOT NULL
ORDER BY rt.ai_confidence DESC NULLS LAST, rt.transaction_date DESC;

-- name: ListTransactionsAboveConfidence :many
-- Fetch AI-suggested transactions above a confidence threshold (for batch approve)
SELECT
    rt.id,
    rt.bank_account_id,
    rt.transaction_date,
    rt.description,
    rt.amount::text AS amount,
    rt.direction,
    rt.status,
    rt.suggested_coa_id,
    rt.ai_confidence,
    rt.suggestion_source,
    sa.code AS suggested_coa_code,
    sa.name AS suggested_coa_name,
    ba.name AS bank_account_name
FROM raw_transactions rt
JOIN bank_accounts ba ON ba.id = rt.bank_account_id
LEFT JOIN accounts sa ON sa.id = rt.suggested_coa_id
WHERE rt.suggestion_source = 'ai'
  AND rt.status = 'pending'
  AND rt.ai_confidence >= $1
ORDER BY rt.ai_confidence DESC;

-- name: AcceptAISuggestion :exec
-- Accept an AI suggestion: copy suggested_coa_id to coa_id, set status to categorized
UPDATE raw_transactions
SET coa_id = suggested_coa_id,
    categorization_source = 'ai',
    categorized_by = $2,
    categorized_at = NOW(),
    status = 'categorized'
WHERE id = $1
  AND suggestion_source = 'ai'
  AND status = 'pending';

-- name: BulkAcceptAISuggestions :exec
-- Batch accept AI suggestions above a confidence threshold
UPDATE raw_transactions
SET coa_id = suggested_coa_id,
    categorization_source = 'ai',
    categorized_by = @categorized_by,
    categorized_at = NOW(),
    status = 'categorized'
WHERE id = ANY(@ids::bigint[])
  AND suggestion_source = 'ai'
  AND status = 'pending';

-- name: ClearAISuggestion :exec
-- Clear AI suggestion from a transaction (used when user manually categorizes differently)
UPDATE raw_transactions
SET suggested_coa_id = NULL,
    ai_confidence = NULL,
    ai_reasoning = NULL
WHERE id = $1;
