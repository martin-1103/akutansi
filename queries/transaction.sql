-- name: ListTransactions :many
SELECT rt.id, rt.bank_account_id, rt.transaction_date, rt.description,
       rt.amount::text AS amount, rt.direction, rt.balance_after::text AS balance_after,
       rt.reference, rt.fingerprint, rt.status,
       rt.coa_id, rt.categorization_source, rt.rule_id,
       rt.categorized_by, rt.categorized_at, rt.approved_by, rt.approved_at,
       rt.rejected_by, rt.rejected_at, rt.rejection_note,
       rt.journal_entry_id, rt.import_id, rt.created_at,
       a.code AS coa_code, a.name AS coa_name,
       ba.name AS bank_account_name, ba.bank_name
FROM raw_transactions rt
LEFT JOIN accounts a ON rt.coa_id = a.id
JOIN bank_accounts ba ON rt.bank_account_id = ba.id
ORDER BY rt.transaction_date DESC, rt.id DESC;

-- name: ListTransactionsByStatus :many
SELECT rt.id, rt.bank_account_id, rt.transaction_date, rt.description,
       rt.amount::text AS amount, rt.direction, rt.balance_after::text AS balance_after,
       rt.reference, rt.fingerprint, rt.status,
       rt.coa_id, rt.categorization_source, rt.rule_id,
       rt.categorized_by, rt.categorized_at, rt.approved_by, rt.approved_at,
       rt.rejected_by, rt.rejected_at, rt.rejection_note,
       rt.journal_entry_id, rt.import_id, rt.created_at,
       a.code AS coa_code, a.name AS coa_name,
       ba.name AS bank_account_name, ba.bank_name
FROM raw_transactions rt
LEFT JOIN accounts a ON rt.coa_id = a.id
JOIN bank_accounts ba ON rt.bank_account_id = ba.id
WHERE rt.status = $1
ORDER BY rt.transaction_date DESC, rt.id DESC;

-- name: GetTransactionByID :one
SELECT rt.id, rt.bank_account_id, rt.transaction_date, rt.description,
       rt.amount::text AS amount, rt.direction, rt.balance_after::text AS balance_after,
       rt.reference, rt.fingerprint, rt.status,
       rt.coa_id, rt.categorization_source, rt.rule_id,
       rt.categorized_by, rt.categorized_at, rt.approved_by, rt.approved_at,
       rt.rejected_by, rt.rejected_at, rt.rejection_note,
       rt.journal_entry_id, rt.import_id, rt.created_at,
       a.code AS coa_code, a.name AS coa_name,
       ba.name AS bank_account_name, ba.bank_name
FROM raw_transactions rt
LEFT JOIN accounts a ON rt.coa_id = a.id
JOIN bank_accounts ba ON rt.bank_account_id = ba.id
WHERE rt.id = $1;

-- name: CategorizeTransaction :exec
UPDATE raw_transactions
SET status = 'categorized',
    coa_id = $2,
    categorization_source = $3,
    rule_id = $4,
    categorized_by = $5,
    categorized_at = NOW()
WHERE id = $1 AND status IN ('pending', 'rejected');

-- name: BulkCategorize :exec
UPDATE raw_transactions
SET status = 'categorized',
    coa_id = @coa_id,
    categorization_source = 'manual',
    categorized_by = @categorized_by,
    categorized_at = NOW()
WHERE id = ANY(@ids::bigint[]) AND status IN ('pending', 'rejected');

-- name: ApproveTransaction :exec
UPDATE raw_transactions
SET status = 'approved',
    approved_by = $2,
    approved_at = NOW()
WHERE id = $1 AND status = 'categorized';

-- name: BulkApprove :exec
UPDATE raw_transactions
SET status = 'approved',
    approved_by = @approved_by,
    approved_at = NOW()
WHERE id = ANY(@ids::bigint[]) AND status = 'categorized';

-- name: RejectTransaction :exec
UPDATE raw_transactions
SET status = 'rejected',
    rejection_note = $2,
    rejected_by = $3,
    rejected_at = NOW()
WHERE id = $1 AND status = 'categorized';

-- name: BulkReject :exec
UPDATE raw_transactions
SET status = 'rejected',
    rejection_note = @rejection_note,
    rejected_by = @rejected_by,
    rejected_at = NOW()
WHERE id = ANY(@ids::bigint[]) AND status = 'categorized';

-- name: MarkTransactionPosted :exec
UPDATE raw_transactions
SET status = 'posted',
    journal_entry_id = $2
WHERE id = $1 AND status = 'approved';

-- name: CountTransactionsByStatus :many
SELECT status, COUNT(*) AS count
FROM raw_transactions
GROUP BY status;

-- name: UnpostTransaction :exec
UPDATE raw_transactions SET status = 'approved', journal_entry_id = NULL WHERE id = $1 AND status = 'posted';
