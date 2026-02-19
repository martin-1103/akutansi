-- +goose Up
-- +goose StatementBegin

-- 1. Add 'Jago' to bank_accounts bank_name CHECK constraint
ALTER TABLE bank_accounts DROP CONSTRAINT bank_accounts_bank_name_check;
ALTER TABLE bank_accounts ADD CONSTRAINT bank_accounts_bank_name_check
    CHECK (bank_name IN ('BCA','Mandiri','BNI','BRI','Jago'));

-- 2. Create imports table for tracking upload history and parse status
CREATE TABLE imports (
    id              BIGSERIAL PRIMARY KEY,
    bank_account_id BIGINT NOT NULL REFERENCES bank_accounts(id),
    filename        TEXT NOT NULL,
    file_path       TEXT NOT NULL,
    file_size       BIGINT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'processing'
                    CHECK (status IN ('processing','parsed','failed','confirmed')),
    error_message   TEXT,
    parsed_data     JSONB,
    transaction_count INT DEFAULT 0,
    created_by      BIGINT REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_imports_bank_account ON imports(bank_account_id, created_at DESC);
CREATE INDEX idx_imports_status ON imports(status);

-- 3. Alter raw_transactions: drop UNIQUE on fingerprint, add import_id
ALTER TABLE raw_transactions DROP CONSTRAINT raw_transactions_fingerprint_key;
ALTER TABLE raw_transactions ADD COLUMN import_id BIGINT REFERENCES imports(id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Reverse: remove import_id from raw_transactions
ALTER TABLE raw_transactions DROP COLUMN IF EXISTS import_id;

-- Reverse: re-add UNIQUE constraint on fingerprint
ALTER TABLE raw_transactions ADD CONSTRAINT raw_transactions_fingerprint_key UNIQUE (fingerprint);

-- Reverse: drop imports table
DROP TABLE IF EXISTS imports;

-- Reverse: revert bank_name CHECK to exclude Jago
ALTER TABLE bank_accounts DROP CONSTRAINT bank_accounts_bank_name_check;
ALTER TABLE bank_accounts ADD CONSTRAINT bank_accounts_bank_name_check
    CHECK (bank_name IN ('BCA','Mandiri','BNI','BRI'));

-- +goose StatementEnd
