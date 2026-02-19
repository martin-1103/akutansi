-- name: GetDashboardBankBalances :many
SELECT
    ba.id AS bank_account_id,
    ba.name,
    ba.bank_name,
    ba.purpose,
    ba.default_coa_id,
    CASE
        WHEN ba.default_coa_id IS NOT NULL THEN
            COALESCE(
                SUM(CASE WHEN jl.side = 'debit' THEN jl.amount ELSE -jl.amount END),
                0
            )::NUMERIC(20,2)
        ELSE NULL
    END AS saldo
FROM bank_accounts ba
LEFT JOIN journal_lines jl ON jl.account_id = ba.default_coa_id
LEFT JOIN journal_entries je ON je.id = jl.journal_entry_id
    AND je.is_void = false
WHERE ba.is_active = true
GROUP BY ba.id, ba.name, ba.bank_name, ba.purpose, ba.default_coa_id
ORDER BY ba.bank_name, ba.name;

-- name: GetDashboardIncomeExpense :one
SELECT
    COALESCE(SUM(CASE
        WHEN a.type = 'revenue' AND jl.side = 'credit' THEN jl.amount
        WHEN a.type = 'revenue' AND jl.side = 'debit'  THEN -jl.amount
        ELSE 0
    END), 0)::NUMERIC(20,2) AS total_pendapatan,
    COALESCE(SUM(CASE
        WHEN a.type = 'expense' AND jl.side = 'debit'  THEN jl.amount
        WHEN a.type = 'expense' AND jl.side = 'credit' THEN -jl.amount
        ELSE 0
    END), 0)::NUMERIC(20,2) AS total_pengeluaran
FROM journal_lines jl
JOIN journal_entries je ON je.id = jl.journal_entry_id
JOIN accounts a ON a.id = jl.account_id
WHERE je.is_void = false
  AND je.source != 'closing'
  AND je.entry_date BETWEEN @start_date AND @end_date;

-- name: GetDashboardReconStatus :many
SELECT
    ba.id AS bank_account_id,
    ba.name,
    ba.bank_name,
    COUNT(rs.id)::int AS total_sessions,
    COUNT(CASE WHEN rs.status = 'completed' THEN 1 END)::int AS completed_sessions,
    COUNT(CASE WHEN rs.status = 'draft' THEN 1 END)::int AS draft_sessions
FROM bank_accounts ba
LEFT JOIN reconciliation_sessions rs ON rs.bank_account_id = ba.id
    AND rs.period_end BETWEEN @start_date AND @end_date
WHERE ba.is_active = true
GROUP BY ba.id, ba.name, ba.bank_name
ORDER BY ba.bank_name, ba.name;

-- name: ListDashboardAuditLog :many
SELECT
    al.id,
    al.table_name,
    al.operation,
    al.record_id,
    al.changed_data,
    al.created_at,
    u.email AS user_email
FROM audit_log al
LEFT JOIN users u ON u.id = al.user_id
WHERE
    (sqlc.narg('before_id')::bigint IS NULL OR al.id < sqlc.narg('before_id')::bigint)
    AND (sqlc.narg('operation')::text IS NULL OR al.operation = sqlc.narg('operation')::text)
    AND (sqlc.narg('start_date')::date IS NULL OR al.created_at::date >= sqlc.narg('start_date')::date)
    AND (sqlc.narg('end_date')::date IS NULL OR al.created_at::date <= sqlc.narg('end_date')::date)
ORDER BY al.id DESC
LIMIT sqlc.arg('limit');
