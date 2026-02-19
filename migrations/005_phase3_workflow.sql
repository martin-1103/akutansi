-- +goose Up
-- +goose StatementBegin

-- 1. Add categorization columns to raw_transactions
ALTER TABLE raw_transactions
    ADD COLUMN coa_id BIGINT REFERENCES accounts(id),
    ADD COLUMN categorization_source TEXT CHECK (categorization_source IN ('manual', 'rule', 'dedicated_account')),
    ADD COLUMN rule_id BIGINT REFERENCES mapping_rules(id),
    ADD COLUMN categorized_by BIGINT REFERENCES users(id),
    ADD COLUMN categorized_at TIMESTAMPTZ,
    ADD COLUMN approved_by BIGINT REFERENCES users(id),
    ADD COLUMN approved_at TIMESTAMPTZ,
    ADD COLUMN rejected_by BIGINT REFERENCES users(id),
    ADD COLUMN rejected_at TIMESTAMPTZ,
    ADD COLUMN rejection_note TEXT;

-- 2. Update status CHECK constraint to add 'categorized'
ALTER TABLE raw_transactions DROP CONSTRAINT IF EXISTS raw_transactions_status_check;
ALTER TABLE raw_transactions ADD CONSTRAINT raw_transactions_status_check
    CHECK (status IN ('pending', 'categorized', 'suggested', 'approved', 'rejected', 'posted', 'skipped'));

-- 3. Grant UPDATE on raw_transactions (staging table, not ledger)
GRANT UPDATE ON raw_transactions TO gassbooks_app;

-- 4. Create SECURITY DEFINER function for voiding journal entries
CREATE OR REPLACE FUNCTION void_journal_entry(
    p_entry_id BIGINT,
    p_void_reason TEXT,
    p_void_entry_id BIGINT
) RETURNS VOID AS $$
BEGIN
    UPDATE journal_entries
    SET is_void = true,
        void_reason = p_void_reason,
        void_entry_id = p_void_entry_id
    WHERE id = p_entry_id AND is_void = false;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Entry % not found or already voided', p_entry_id;
    END IF;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;
GRANT EXECUTE ON FUNCTION void_journal_entry(BIGINT, TEXT, BIGINT) TO gassbooks_app;

-- 5. Create journal entry number sequence
CREATE SEQUENCE IF NOT EXISTS journal_entry_seq START 1;
GRANT USAGE ON SEQUENCE journal_entry_seq TO gassbooks_app;

-- 6. Add indexes
CREATE INDEX idx_raw_tx_status ON raw_transactions(status);
CREATE INDEX idx_raw_tx_coa ON raw_transactions(coa_id);
CREATE INDEX idx_mapping_rules_bank ON mapping_rules(bank_account_id, direction);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop indexes
DROP INDEX IF EXISTS idx_mapping_rules_bank;
DROP INDEX IF EXISTS idx_raw_tx_coa;
DROP INDEX IF EXISTS idx_raw_tx_status;

-- Drop sequence
DROP SEQUENCE IF EXISTS journal_entry_seq;

-- Drop void function
DROP FUNCTION IF EXISTS void_journal_entry(BIGINT, TEXT, BIGINT);

-- Revoke UPDATE on raw_transactions
REVOKE UPDATE ON raw_transactions FROM gassbooks_app;

-- Restore original status CHECK constraint
ALTER TABLE raw_transactions DROP CONSTRAINT IF EXISTS raw_transactions_status_check;
ALTER TABLE raw_transactions ADD CONSTRAINT raw_transactions_status_check
    CHECK (status IN ('pending', 'suggested', 'approved', 'rejected', 'posted', 'skipped'));

-- Drop categorization columns from raw_transactions
ALTER TABLE raw_transactions
    DROP COLUMN IF EXISTS rejection_note,
    DROP COLUMN IF EXISTS rejected_at,
    DROP COLUMN IF EXISTS rejected_by,
    DROP COLUMN IF EXISTS approved_at,
    DROP COLUMN IF EXISTS approved_by,
    DROP COLUMN IF EXISTS categorized_at,
    DROP COLUMN IF EXISTS categorized_by,
    DROP COLUMN IF EXISTS rule_id,
    DROP COLUMN IF EXISTS categorization_source,
    DROP COLUMN IF EXISTS coa_id;

-- +goose StatementEnd
