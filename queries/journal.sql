-- name: CreateJournalEntry :one
INSERT INTO journal_entries (entry_number, fiscal_period_id, entry_date, description, source, source_ref_id, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: CreateJournalLine :exec
INSERT INTO journal_lines (journal_entry_id, account_id, amount, side, description, line_order)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: CheckJournalBalance :one
SELECT (
    COALESCE(SUM(CASE WHEN side = 'debit' THEN amount ELSE 0 END), 0) =
    COALESCE(SUM(CASE WHEN side = 'credit' THEN amount ELSE 0 END), 0)
) AS is_balanced
FROM journal_lines
WHERE journal_entry_id = $1;

-- name: NextEntryNumber :one
SELECT ($1::text || LPAD(nextval('journal_entry_seq')::text, 4, '0'))::text AS entry_number;

-- name: GetJournalEntry :one
SELECT je.*, fp.year, fp.month
FROM journal_entries je
JOIN fiscal_periods fp ON je.fiscal_period_id = fp.id
WHERE je.id = $1;

-- name: GetJournalLines :many
SELECT jl.*, a.code AS account_code, a.name AS account_name, jl.amount::text AS amount_str
FROM journal_lines jl
JOIN accounts a ON jl.account_id = a.id
WHERE jl.journal_entry_id = $1
ORDER BY jl.line_order;

-- name: ListJournalEntries :many
SELECT je.id, je.entry_number, je.entry_date, je.description, je.source,
       je.source_ref_id, je.is_void, je.void_reason, je.void_entry_id, je.created_at,
       fp.year, fp.month
FROM journal_entries je
JOIN fiscal_periods fp ON je.fiscal_period_id = fp.id
WHERE je.entry_date >= $1::date
  AND je.entry_date <= $2::date
ORDER BY je.entry_date DESC, je.id DESC;

-- name: ListJournalEntriesAll :many
SELECT je.id, je.entry_number, je.entry_date, je.description, je.source,
       je.source_ref_id, je.is_void, je.void_reason, je.void_entry_id, je.created_at,
       fp.year, fp.month
FROM journal_entries je
JOIN fiscal_periods fp ON je.fiscal_period_id = fp.id
ORDER BY je.entry_date DESC, je.id DESC
LIMIT 100;

-- name: GetAccountLedger :many
SELECT jl.id, jl.amount::text AS amount_str, jl.side, jl.description AS line_description,
       je.id AS journal_entry_id, je.entry_number, je.entry_date, je.description AS entry_description,
       je.source, je.is_void
FROM journal_lines jl
JOIN journal_entries je ON jl.journal_entry_id = je.id
WHERE jl.account_id = $1
  AND je.entry_date >= $2::date
  AND je.entry_date <= $3::date
ORDER BY je.entry_date DESC, je.id DESC, jl.line_order;

-- name: CallVoidJournalEntry :exec
SELECT void_journal_entry($1, $2, $3);
