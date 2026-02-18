-- name: CreateAuditLog :exec
INSERT INTO audit_log (table_name, operation, record_id, user_id, changed_data)
VALUES ($1, $2, $3, $4, $5);
