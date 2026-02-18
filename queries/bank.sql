-- name: ListBankAccounts :many
SELECT ba.id, ba.name, ba.bank_name, ba.account_number, ba.account_holder,
       ba.purpose, ba.default_coa_id, ba.is_active, ba.created_at,
       a.code AS default_coa_code, a.name AS default_coa_name
FROM bank_accounts ba
LEFT JOIN accounts a ON ba.default_coa_id = a.id
WHERE ba.is_active = true
ORDER BY ba.created_at DESC;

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
