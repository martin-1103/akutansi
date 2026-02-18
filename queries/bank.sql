-- name: ListBankAccounts :many
SELECT id, name, bank_name, account_number, account_holder,
       purpose, default_coa_id, is_active, created_at
FROM bank_accounts
WHERE is_active = true
ORDER BY created_at DESC;

-- name: GetBankAccountByID :one
SELECT id, name, bank_name, account_number, account_holder,
       purpose, default_coa_id, is_active, created_at
FROM bank_accounts
WHERE id = $1;

-- name: CreateBankAccount :one
INSERT INTO bank_accounts (name, bank_name, account_number, account_holder, purpose, default_coa_id, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateBankAccount :one
UPDATE bank_accounts
SET name = $2, bank_name = $3, account_number = $4,
    account_holder = $5, purpose = $6, default_coa_id = $7
WHERE id = $1
RETURNING *;

-- name: DeactivateBankAccount :exec
UPDATE bank_accounts SET is_active = false WHERE id = $1;
