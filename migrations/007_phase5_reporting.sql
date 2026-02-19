-- +goose Up
-- +goose StatementBegin

-- 1. Reconciliation sessions table
CREATE TABLE reconciliation_sessions (
    id                BIGSERIAL PRIMARY KEY,
    bank_account_id   BIGINT NOT NULL REFERENCES bank_accounts(id),
    period_start      DATE NOT NULL,
    period_end        DATE NOT NULL,
    book_balance      NUMERIC(20,2),
    bank_balance      NUMERIC(20,2),
    bank_balance_source TEXT NOT NULL DEFAULT 'auto'
                      CHECK (bank_balance_source IN ('auto', 'manual')),
    status            TEXT NOT NULL DEFAULT 'draft'
                      CHECK (status IN ('draft', 'completed')),
    notes             TEXT,
    session_state     JSONB,
    created_by        BIGINT NOT NULL REFERENCES users(id),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Reconciliation discrepancy items
CREATE TABLE reconciliation_items (
    id                    BIGSERIAL PRIMARY KEY,
    session_id            BIGINT NOT NULL REFERENCES reconciliation_sessions(id) ON DELETE CASCADE,
    description           TEXT NOT NULL,
    amount                NUMERIC(20,2) NOT NULL,
    item_type             TEXT NOT NULL CHECK (item_type IN ('book_only', 'bank_only', 'amount_mismatch')),
    resolution            TEXT CHECK (resolution IN ('adjustment_journal', 'acknowledged')),
    resolution_ref_id     BIGINT REFERENCES journal_entries(id),
    resolved_by           BIGINT REFERENCES users(id),
    resolved_at           TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 3. Cash flow classification overrides
CREATE TABLE cash_flow_classifications (
    id           BIGSERIAL PRIMARY KEY,
    account_id   BIGINT NOT NULL REFERENCES accounts(id) UNIQUE,
    category     TEXT NOT NULL CHECK (category IN ('operating', 'investing', 'financing')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. Indexes
CREATE INDEX idx_recon_session_bank ON reconciliation_sessions(bank_account_id, period_end DESC);
CREATE INDEX idx_recon_items_session ON reconciliation_items(session_id);
CREATE INDEX idx_cash_flow_class_account ON cash_flow_classifications(account_id);

-- 5. Grants for gassbooks_app role
GRANT SELECT, INSERT, UPDATE, DELETE ON reconciliation_sessions TO gassbooks_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON reconciliation_items TO gassbooks_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON cash_flow_classifications TO gassbooks_app;
GRANT USAGE ON SEQUENCE reconciliation_sessions_id_seq TO gassbooks_app;
GRANT USAGE ON SEQUENCE reconciliation_items_id_seq TO gassbooks_app;
GRANT USAGE ON SEQUENCE cash_flow_classifications_id_seq TO gassbooks_app;

-- 6. SECURITY DEFINER function for bulk voiding closing entries
-- (gassbooks_app has no direct UPDATE on journal_entries; consistent with Phase 3 pattern)
CREATE OR REPLACE FUNCTION void_closing_entries(
    p_fiscal_period_id BIGINT
) RETURNS INT AS $$
DECLARE
    affected INT;
BEGIN
    UPDATE journal_entries
    SET is_void = true, void_reason = 'Period reopened'
    WHERE fiscal_period_id = p_fiscal_period_id
      AND source = 'closing'
      AND is_void = false;
    GET DIAGNOSTICS affected = ROW_COUNT;
    RETURN affected;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;
GRANT EXECUTE ON FUNCTION void_closing_entries(BIGINT) TO gassbooks_app;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop function
DROP FUNCTION IF EXISTS void_closing_entries(BIGINT);

-- Drop indexes
DROP INDEX IF EXISTS idx_cash_flow_class_account;
DROP INDEX IF EXISTS idx_recon_items_session;
DROP INDEX IF EXISTS idx_recon_session_bank;

-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS reconciliation_items;
DROP TABLE IF EXISTS reconciliation_sessions;
DROP TABLE IF EXISTS cash_flow_classifications;

-- +goose StatementEnd
