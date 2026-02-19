-- name: CreateImport :one
INSERT INTO imports (bank_account_id, filename, file_path, file_size, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetImportByID :one
SELECT i.id, i.bank_account_id, i.filename, i.file_path, i.file_size,
       i.status, i.error_message, i.transaction_count, i.created_by,
       i.created_at, i.updated_at,
       ba.name AS bank_account_name, ba.bank_name
FROM imports i
JOIN bank_accounts ba ON i.bank_account_id = ba.id
WHERE i.id = $1;

-- name: ListImportsByUser :many
SELECT i.id, i.bank_account_id, i.filename, i.status, i.error_message,
       i.transaction_count, i.created_at, i.updated_at,
       ba.name AS bank_account_name, ba.bank_name
FROM imports i
JOIN bank_accounts ba ON i.bank_account_id = ba.id
WHERE i.created_by = $1
ORDER BY i.created_at DESC;

-- name: UpdateImportStatus :one
UPDATE imports
SET status = $2,
    error_message = $3,
    transaction_count = $4,
    parsed_data = $5,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: GetImportParsedData :one
SELECT parsed_data FROM imports WHERE id = $1;

-- name: InsertRawTransaction :one
INSERT INTO raw_transactions (bank_account_id, transaction_date, description, amount, direction, balance_after, reference, fingerprint, import_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetExistingFingerprints :many
SELECT fingerprint FROM raw_transactions WHERE bank_account_id = $1;

-- name: ListStagingTransactions :many
SELECT rt.id, rt.bank_account_id, ba.name AS bank_account_name,
       ba.bank_name, rt.transaction_date, rt.description, rt.amount,
       rt.direction, rt.status, rt.fingerprint, rt.import_id, rt.created_at
FROM raw_transactions rt
JOIN bank_accounts ba ON ba.id = rt.bank_account_id
WHERE (sqlc.narg('bank_account_id')::BIGINT IS NULL OR rt.bank_account_id = sqlc.narg('bank_account_id'))
  AND (sqlc.narg('date_from')::DATE IS NULL OR rt.transaction_date >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::DATE IS NULL OR rt.transaction_date <= sqlc.narg('date_to'))
  AND (sqlc.narg('search')::TEXT IS NULL OR rt.description ILIKE '%' || sqlc.narg('search') || '%')
ORDER BY rt.transaction_date ASC;
