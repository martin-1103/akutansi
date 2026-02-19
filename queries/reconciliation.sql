-- name: CreateReconciliationSession :one
INSERT INTO reconciliation_sessions (
    bank_account_id, period_start, period_end,
    book_balance, bank_balance, bank_balance_source,
    status, notes, session_state, created_by
) VALUES (
    @bank_account_id, @period_start, @period_end,
    @book_balance, @bank_balance, @bank_balance_source,
    'draft', @notes, @session_state, @created_by
) RETURNING *;

-- name: GetReconciliationSession :one
SELECT rs.*, ba.name AS bank_account_name, ba.bank_name
FROM reconciliation_sessions rs
JOIN bank_accounts ba ON ba.id = rs.bank_account_id
WHERE rs.id = @id;

-- name: ListReconciliationSessions :many
SELECT rs.*, ba.name AS bank_account_name, ba.bank_name
FROM reconciliation_sessions rs
JOIN bank_accounts ba ON ba.id = rs.bank_account_id
ORDER BY rs.updated_at DESC;

-- name: UpdateReconciliationSession :one
-- Uses optimistic locking via expected_updated_at.
-- If updated_at doesn't match, no rows are returned -> service returns conflict error.
UPDATE reconciliation_sessions
SET book_balance = @book_balance,
    bank_balance = @bank_balance,
    bank_balance_source = @bank_balance_source,
    status = @status,
    notes = @notes,
    session_state = @session_state,
    updated_at = NOW()
WHERE id = @id AND updated_at = @expected_updated_at
RETURNING *;

-- name: GetBookBalance :one
-- Book balance for a bank CoA account at end of period.
-- Debit - Credit = balance (bank asset accounts are debit-normal).
SELECT
    (COALESCE(SUM(CASE WHEN jl.side = 'debit' THEN jl.amount ELSE 0 END), 0) -
    COALESCE(SUM(CASE WHEN jl.side = 'credit' THEN jl.amount ELSE 0 END), 0))::NUMERIC(20,2) AS book_balance
FROM journal_lines jl
JOIN journal_entries je ON je.id = jl.journal_entry_id
WHERE jl.account_id = @bank_coa_id
  AND je.is_void = false
  AND je.entry_date <= @end_date;

-- name: GetBankBalanceFromMutations :one
-- Auto-calculated bank balance from imported raw_transactions.
SELECT
    (COALESCE(SUM(CASE WHEN rt.direction = 'credit' THEN rt.amount ELSE -rt.amount END), 0))::NUMERIC(20,2) AS bank_balance
FROM raw_transactions rt
WHERE rt.bank_account_id = @bank_account_id
  AND rt.transaction_date <= @end_date
  AND rt.status NOT IN ('rejected', 'skipped');

-- name: ListReconciliationItems :many
SELECT * FROM reconciliation_items WHERE session_id = @session_id ORDER BY id;

-- name: CreateReconciliationItem :one
INSERT INTO reconciliation_items (
    session_id, description, amount, item_type
) VALUES (@session_id, @description, @amount, @item_type)
RETURNING *;

-- name: ResolveReconciliationItem :one
UPDATE reconciliation_items
SET resolution = @resolution,
    resolution_ref_id = @resolution_ref_id,
    resolved_by = @resolved_by,
    resolved_at = NOW()
WHERE id = @id
RETURNING *;

-- name: DeleteReconciliationItem :exec
DELETE FROM reconciliation_items WHERE id = @id;

-- name: CountUnresolvedItems :one
SELECT COUNT(*)::int AS count FROM reconciliation_items
WHERE session_id = @session_id AND resolution IS NULL;
