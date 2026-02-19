-- name: GetIncomeStatement :many
-- Returns revenue and expense account balances for a date range.
-- For revenue (normal_balance='credit'): balance = credit_total - debit_total
-- For expense (normal_balance='debit'): balance = debit_total - credit_total
-- Compute the balance sign in Go, not SQL.
SELECT
    a.id AS account_id,
    a.code,
    a.name,
    a.type,
    a.normal_balance,
    a.parent_id,
    a.depth,
    COALESCE(SUM(CASE WHEN jl.side = 'credit' THEN jl.amount ELSE 0 END), 0)::NUMERIC(20,2) AS credit_total,
    COALESCE(SUM(CASE WHEN jl.side = 'debit' THEN jl.amount ELSE 0 END), 0)::NUMERIC(20,2) AS debit_total
FROM accounts a
LEFT JOIN journal_lines jl ON jl.account_id = a.id
LEFT JOIN journal_entries je ON je.id = jl.journal_entry_id
    AND je.is_void = false
    AND je.source != 'closing'
    AND je.entry_date BETWEEN @start_date AND @end_date
WHERE a.is_active = true
  AND a.type IN ('revenue', 'expense')
GROUP BY a.id, a.code, a.name, a.type, a.normal_balance, a.parent_id, a.depth
ORDER BY a.code;

-- name: GetBalanceSheet :many
-- Returns cumulative balances AS OF a specific date for asset, liability, equity accounts.
-- Neraca is cumulative (all time up to as_of_date).
-- Current period P&L must be computed separately in Go and added as "Laba Periode Berjalan" under equity.
SELECT
    a.id AS account_id,
    a.code,
    a.name,
    a.type,
    a.normal_balance,
    a.parent_id,
    a.depth,
    COALESCE(SUM(CASE WHEN jl.side = 'debit' THEN jl.amount ELSE 0 END), 0)::NUMERIC(20,2) AS debit_total,
    COALESCE(SUM(CASE WHEN jl.side = 'credit' THEN jl.amount ELSE 0 END), 0)::NUMERIC(20,2) AS credit_total
FROM accounts a
LEFT JOIN journal_lines jl ON jl.account_id = a.id
LEFT JOIN journal_entries je ON je.id = jl.journal_entry_id
    AND je.is_void = false
    AND je.entry_date <= @as_of_date
WHERE a.is_active = true
  AND a.type IN ('asset', 'liability', 'equity')
GROUP BY a.id, a.code, a.name, a.type, a.normal_balance, a.parent_id, a.depth
ORDER BY a.code;

-- name: GetTrialBalance :many
-- Returns all active account debit/credit totals for a date range.
SELECT
    a.id AS account_id,
    a.code,
    a.name,
    a.type,
    a.normal_balance,
    a.parent_id,
    a.depth,
    COALESCE(SUM(CASE WHEN jl.side = 'debit' THEN jl.amount ELSE 0 END), 0)::NUMERIC(20,2) AS total_debit,
    COALESCE(SUM(CASE WHEN jl.side = 'credit' THEN jl.amount ELSE 0 END), 0)::NUMERIC(20,2) AS total_credit
FROM accounts a
LEFT JOIN journal_lines jl ON jl.account_id = a.id
LEFT JOIN journal_entries je ON je.id = jl.journal_entry_id
    AND je.is_void = false
    AND je.entry_date BETWEEN @start_date AND @end_date
WHERE a.is_active = true
GROUP BY a.id, a.code, a.name, a.type, a.normal_balance, a.parent_id, a.depth
ORDER BY a.code;

-- name: GetCashFlowDirect :many
-- Returns cash inflows/outflows grouped by counterparty account.
-- Only includes journal entries that touch a cash account (asset accounts with code prefix '10').
-- Default classification when no cash_flow_classifications override exists is computed in Go.
SELECT
    a.id AS account_id,
    a.code,
    a.name,
    a.type,
    COALESCE(cf.category, 'operating') AS cash_flow_category,
    COALESCE(SUM(CASE WHEN jl.side = 'debit' THEN jl.amount ELSE 0 END), 0)::NUMERIC(20,2) AS debit_total,
    COALESCE(SUM(CASE WHEN jl.side = 'credit' THEN jl.amount ELSE 0 END), 0)::NUMERIC(20,2) AS credit_total
FROM journal_lines jl
JOIN journal_entries je ON je.id = jl.journal_entry_id
JOIN accounts a ON a.id = jl.account_id
LEFT JOIN cash_flow_classifications cf ON cf.account_id = a.id
WHERE je.is_void = false
  AND je.source NOT IN ('closing', 'opening_balance')
  AND je.entry_date BETWEEN @start_date AND @end_date
  AND a.code NOT LIKE '10%'
  AND je.id IN (
      SELECT DISTINCT jl2.journal_entry_id
      FROM journal_lines jl2
      JOIN accounts a2 ON a2.id = jl2.account_id
      WHERE a2.code LIKE '10%'
  )
GROUP BY a.id, a.code, a.name, a.type, cf.category
ORDER BY cf.category, a.code;

-- name: GetWorkingCapitalChanges :many
-- Returns working capital account balances at period start and end for indirect cash flow method.
-- Change = balance_end - balance_start (compute in Go).
SELECT
    a.id AS account_id,
    a.code,
    a.name,
    a.type,
    COALESCE(SUM(CASE
        WHEN je.entry_date < @start_date THEN
            CASE WHEN jl.side = 'debit' THEN jl.amount ELSE -jl.amount END
        ELSE 0
    END), 0)::NUMERIC(20,2) AS balance_start,
    COALESCE(SUM(
        CASE WHEN jl.side = 'debit' THEN jl.amount ELSE -jl.amount END
    ), 0)::NUMERIC(20,2) AS balance_end
FROM accounts a
LEFT JOIN journal_lines jl ON jl.account_id = a.id
LEFT JOIN journal_entries je ON je.id = jl.journal_entry_id
    AND je.is_void = false
    AND je.entry_date <= @end_date
WHERE a.is_active = true
  AND a.type IN ('asset', 'liability')
  AND a.code NOT LIKE '10%'
  AND a.is_leaf = true
GROUP BY a.id, a.code, a.name, a.type
ORDER BY a.code;

-- name: GetJournalEntriesForAccount :many
-- Drill-down: returns journal entries for a specific account in a date range.
-- Used when user clicks an amount in a financial statement.
SELECT
    je.id,
    je.entry_number,
    je.entry_date,
    je.description AS entry_description,
    je.source,
    jl.amount,
    jl.side,
    jl.description AS line_description
FROM journal_lines jl
JOIN journal_entries je ON je.id = jl.journal_entry_id
WHERE jl.account_id = @account_id
  AND je.is_void = false
  AND je.entry_date BETWEEN @start_date AND @end_date
ORDER BY je.entry_date DESC, je.id DESC;
