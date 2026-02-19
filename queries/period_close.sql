-- name: GetRevenueBalancesForClosing :many
-- Returns revenue accounts with non-zero balances for closing entry generation.
-- Balance = credit_total - debit_total (revenue is credit-normal).
SELECT
    a.id AS account_id,
    a.code,
    a.name,
    (COALESCE(SUM(CASE WHEN jl.side = 'credit' THEN jl.amount ELSE 0 END), 0) -
    COALESCE(SUM(CASE WHEN jl.side = 'debit' THEN jl.amount ELSE 0 END), 0))::NUMERIC(20,2) AS balance
FROM accounts a
JOIN journal_lines jl ON jl.account_id = a.id
JOIN journal_entries je ON je.id = jl.journal_entry_id
WHERE a.type = 'revenue'
  AND je.is_void = false
  AND je.source != 'closing'
  AND je.entry_date BETWEEN @start_date AND @end_date
GROUP BY a.id, a.code, a.name
HAVING COALESCE(SUM(CASE WHEN jl.side = 'credit' THEN jl.amount ELSE 0 END), 0) -
       COALESCE(SUM(CASE WHEN jl.side = 'debit' THEN jl.amount ELSE 0 END), 0) != 0;

-- name: GetExpenseBalancesForClosing :many
-- Returns expense accounts with non-zero balances for closing entry generation.
-- Balance = debit_total - credit_total (expense is debit-normal).
SELECT
    a.id AS account_id,
    a.code,
    a.name,
    (COALESCE(SUM(CASE WHEN jl.side = 'debit' THEN jl.amount ELSE 0 END), 0) -
    COALESCE(SUM(CASE WHEN jl.side = 'credit' THEN jl.amount ELSE 0 END), 0))::NUMERIC(20,2) AS balance
FROM accounts a
JOIN journal_lines jl ON jl.account_id = a.id
JOIN journal_entries je ON je.id = jl.journal_entry_id
WHERE a.type = 'expense'
  AND je.is_void = false
  AND je.source != 'closing'
  AND je.entry_date BETWEEN @start_date AND @end_date
GROUP BY a.id, a.code, a.name
HAVING COALESCE(SUM(CASE WHEN jl.side = 'debit' THEN jl.amount ELSE 0 END), 0) -
       COALESCE(SUM(CASE WHEN jl.side = 'credit' THEN jl.amount ELSE 0 END), 0) != 0;

-- name: GetRetainedEarningsAccount :one
-- Returns the Laba Ditahan (Retained Earnings) account for closing entries.
SELECT id, code, name FROM accounts WHERE code = '302' AND is_active = true;

-- name: CountPendingTransactionsInPeriod :one
-- Period close checklist: count unprocessed transactions in date range.
SELECT COUNT(*)::int AS count FROM raw_transactions
WHERE status IN ('pending', 'categorized', 'suggested')
  AND transaction_date BETWEEN @start_date AND @end_date;

-- name: CountUnresolvedReconItemsInPeriod :one
-- Period close checklist: count unresolved reconciliation items in date range.
SELECT COUNT(*)::int AS count FROM reconciliation_items ri
JOIN reconciliation_sessions rs ON rs.id = ri.session_id
WHERE ri.resolution IS NULL
  AND rs.period_start >= @start_date
  AND rs.period_end <= @end_date;

-- name: GetClosingEntriesForPeriod :many
-- Returns existing closing entries for a fiscal period.
SELECT * FROM journal_entries
WHERE fiscal_period_id = @fiscal_period_id
  AND source = 'closing'
  AND is_void = false;

-- name: CallVoidClosingEntries :one
-- Bulk void closing entries for period reopen using SECURITY DEFINER function.
-- Returns the number of entries voided.
SELECT void_closing_entries(@fiscal_period_id) AS voided_count;

-- name: GetCashFlowClassification :one
SELECT * FROM cash_flow_classifications WHERE account_id = @account_id;

-- name: UpsertCashFlowClassification :one
INSERT INTO cash_flow_classifications (account_id, category)
VALUES (@account_id, @category)
ON CONFLICT (account_id) DO UPDATE SET category = @category, updated_at = NOW()
RETURNING *;

-- name: ListCashFlowClassifications :many
SELECT cf.*, a.code, a.name AS account_name
FROM cash_flow_classifications cf
JOIN accounts a ON a.id = cf.account_id
ORDER BY a.code;
