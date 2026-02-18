-- name: GetCoaTree :many
WITH RECURSIVE tree AS (
    SELECT id, code, name, type, normal_balance, parent_id,
           depth, is_leaf, is_active, description, created_at
    FROM accounts
    WHERE parent_id IS NULL
    UNION ALL
    SELECT a.id, a.code, a.name, a.type, a.normal_balance, a.parent_id,
           a.depth, a.is_leaf, a.is_active, a.description, a.created_at
    FROM accounts a
    JOIN tree t ON a.parent_id = t.id
)
SELECT * FROM tree ORDER BY code;

-- name: GetAccountByID :one
SELECT id, code, name, type, normal_balance, parent_id,
       depth, is_leaf, is_active, description, created_at
FROM accounts
WHERE id = $1;

-- name: GetAccountByCode :one
SELECT id, code, name, type, normal_balance, parent_id,
       depth, is_leaf, is_active, description, created_at
FROM accounts
WHERE code = $1;

-- name: ListActiveLeafAccounts :many
SELECT id, code, name, type, normal_balance, parent_id,
       depth, is_leaf, is_active, description, created_at
FROM accounts
WHERE is_active = true AND is_leaf = true
ORDER BY code;

-- name: CreateAccount :one
INSERT INTO accounts (code, name, type, normal_balance, parent_id, depth, is_leaf, description, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateAccount :one
UPDATE accounts
SET name = $2, description = $3
WHERE id = $1
RETURNING *;

-- name: DeactivateAccount :exec
UPDATE accounts SET is_active = false WHERE id = $1;

-- name: GetAccountChildren :many
SELECT id FROM accounts WHERE parent_id = $1;
