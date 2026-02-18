-- +goose Up
-- +goose StatementBegin
-- NOTE: Run goose Up as the PostgreSQL superuser (postgres) for this migration.
-- The app user (gassbooks_app) cannot GRANT/REVOKE its own permissions.
--
-- To create the app user before running this:
--   CREATE USER gassbooks_app WITH PASSWORD 'your_password';
--   GRANT CONNECT ON DATABASE gassbooks TO gassbooks_app;
--   GRANT USAGE ON SCHEMA public TO gassbooks_app;

-- Append-only: revoke UPDATE and DELETE on financial ledger tables
REVOKE UPDATE, DELETE ON journal_entries FROM gassbooks_app;
REVOKE UPDATE, DELETE ON journal_lines FROM gassbooks_app;
REVOKE UPDATE, DELETE ON raw_transactions FROM gassbooks_app;

-- Full CRUD on configuration tables
GRANT SELECT, INSERT, UPDATE, DELETE ON accounts TO gassbooks_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON bank_accounts TO gassbooks_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON users TO gassbooks_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON fiscal_periods TO gassbooks_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON mapping_rules TO gassbooks_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON audit_log TO gassbooks_app;

-- INSERT only on financial tables (app can create but not modify)
GRANT SELECT, INSERT ON journal_entries TO gassbooks_app;
GRANT SELECT, INSERT ON journal_lines TO gassbooks_app;
GRANT SELECT, INSERT ON raw_transactions TO gassbooks_app;

-- Sequences for BIGSERIAL columns
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO gassbooks_app;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- No rollback for permissions — restore manually if needed
-- +goose StatementEnd
