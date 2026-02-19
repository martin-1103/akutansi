-- +goose Up
-- +goose StatementBegin

-- 1. Enable pg_trgm extension for fuzzy text matching
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- 2. Add AI suggestion columns to raw_transactions
ALTER TABLE raw_transactions
    ADD COLUMN suggested_coa_id   BIGINT REFERENCES accounts(id),
    ADD COLUMN ai_confidence      INT CHECK (ai_confidence BETWEEN 0 AND 100),
    ADD COLUMN ai_reasoning       TEXT,
    ADD COLUMN suggestion_source  TEXT CHECK (suggestion_source IN ('ai', 'rule', 'manual'));

-- 3. Update categorization_source CHECK to include 'ai'
ALTER TABLE raw_transactions DROP CONSTRAINT IF EXISTS raw_transactions_categorization_source_check;
ALTER TABLE raw_transactions ADD CONSTRAINT raw_transactions_categorization_source_check
    CHECK (categorization_source IN ('manual', 'rule', 'dedicated_account', 'ai'));

-- 4. Create ai_corrections table for few-shot learning
CREATE TABLE ai_corrections (
    id                  BIGSERIAL PRIMARY KEY,
    raw_transaction_id  BIGINT NOT NULL REFERENCES raw_transactions(id),
    bank_account_id     BIGINT NOT NULL REFERENCES bank_accounts(id),
    original_description TEXT NOT NULL,
    amount              NUMERIC(20,2) NOT NULL,
    direction           TEXT NOT NULL CHECK (direction IN ('debit','credit')),
    original_coa_id     BIGINT REFERENCES accounts(id),
    corrected_coa_id    BIGINT NOT NULL REFERENCES accounts(id),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by          BIGINT NOT NULL REFERENCES users(id)
);

-- 5. Create indexes for ai_corrections
CREATE INDEX idx_ai_corrections_description_trgm
    ON ai_corrections USING GIN (original_description gin_trgm_ops);
CREATE INDEX idx_ai_corrections_multi_signal
    ON ai_corrections (bank_account_id, direction);
CREATE INDEX idx_ai_corrections_pattern
    ON ai_corrections (corrected_coa_id, bank_account_id);

-- 6. Create ai_rule_suggestions table
CREATE TABLE ai_rule_suggestions (
    id                  BIGSERIAL PRIMARY KEY,
    bank_account_id     BIGINT NOT NULL REFERENCES bank_accounts(id),
    direction           TEXT CHECK (direction IN ('debit','credit')),
    keyword_pattern     TEXT NOT NULL,
    suggested_coa_id    BIGINT NOT NULL REFERENCES accounts(id),
    correction_count    INT NOT NULL DEFAULT 0,
    status              TEXT NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending','accepted','dismissed')),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at         TIMESTAMPTZ,
    resolved_by         BIGINT REFERENCES users(id)
);

-- 7. Add index on raw_transactions for AI suggestion status
CREATE INDEX idx_raw_tx_suggestion_source ON raw_transactions(suggestion_source);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_raw_tx_suggestion_source;
DROP TABLE IF EXISTS ai_rule_suggestions;
DROP INDEX IF EXISTS idx_ai_corrections_pattern;
DROP INDEX IF EXISTS idx_ai_corrections_multi_signal;
DROP INDEX IF EXISTS idx_ai_corrections_description_trgm;
DROP TABLE IF EXISTS ai_corrections;

-- Restore original categorization_source CHECK
ALTER TABLE raw_transactions DROP CONSTRAINT IF EXISTS raw_transactions_categorization_source_check;
ALTER TABLE raw_transactions ADD CONSTRAINT raw_transactions_categorization_source_check
    CHECK (categorization_source IN ('manual', 'rule', 'dedicated_account'));

ALTER TABLE raw_transactions
    DROP COLUMN IF EXISTS suggested_coa_id,
    DROP COLUMN IF EXISTS ai_confidence,
    DROP COLUMN IF EXISTS ai_reasoning,
    DROP COLUMN IF EXISTS suggestion_source;

DROP EXTENSION IF EXISTS pg_trgm;

-- +goose StatementEnd
