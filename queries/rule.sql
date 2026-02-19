-- name: ListRules :many
SELECT mr.id, mr.bank_account_id, mr.direction, mr.keyword, mr.coa_id, mr.priority, mr.created_at,
       a.code AS coa_code, a.name AS coa_name,
       ba.name AS bank_account_name
FROM mapping_rules mr
JOIN accounts a ON mr.coa_id = a.id
JOIN bank_accounts ba ON mr.bank_account_id = ba.id
ORDER BY mr.id;

-- name: GetRuleByID :one
SELECT mr.id, mr.bank_account_id, mr.direction, mr.keyword, mr.coa_id, mr.priority, mr.created_at,
       a.code AS coa_code, a.name AS coa_name,
       ba.name AS bank_account_name
FROM mapping_rules mr
JOIN accounts a ON mr.coa_id = a.id
JOIN bank_accounts ba ON mr.bank_account_id = ba.id
WHERE mr.id = $1;

-- name: CreateRule :one
INSERT INTO mapping_rules (bank_account_id, direction, keyword, coa_id, priority)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateRule :one
UPDATE mapping_rules
SET bank_account_id = $2, direction = $3, keyword = $4, coa_id = $5, priority = $6
WHERE id = $1
RETURNING *;

-- name: DeleteRule :exec
DELETE FROM mapping_rules WHERE id = $1;

-- name: GetMatchingRules :many
SELECT mr.id, mr.bank_account_id, mr.direction, mr.keyword, mr.coa_id, mr.priority, mr.created_at,
       a.code AS coa_code, a.name AS coa_name
FROM mapping_rules mr
JOIN accounts a ON mr.coa_id = a.id
WHERE mr.bank_account_id = $1
  AND (mr.direction IS NULL OR mr.direction = $2 OR mr.direction = 'any')
ORDER BY mr.id;
