-- +goose Up
-- +goose StatementBegin

-- 1. Users
CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    is_active     BOOLEAN NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Chart of Accounts (4-level adjacency list)
CREATE TABLE accounts (
    id             BIGSERIAL PRIMARY KEY,
    code           TEXT NOT NULL UNIQUE,
    name           TEXT NOT NULL,
    type           TEXT NOT NULL CHECK (type IN ('asset','liability','equity','revenue','expense')),
    normal_balance TEXT NOT NULL CHECK (normal_balance IN ('debit','credit')),
    parent_id      BIGINT REFERENCES accounts(id),
    depth          INT NOT NULL DEFAULT 0,
    is_leaf        BOOLEAN NOT NULL DEFAULT false,
    is_active      BOOLEAN NOT NULL DEFAULT true,
    description    TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by     BIGINT REFERENCES users(id)
);

-- 3. Fiscal periods
CREATE TABLE fiscal_periods (
    id         BIGSERIAL PRIMARY KEY,
    year       INT NOT NULL,
    month      INT NOT NULL CHECK (month BETWEEN 1 AND 12),
    start_date DATE NOT NULL,
    end_date   DATE NOT NULL,
    status     TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open','closed')),
    closed_by  BIGINT REFERENCES users(id),
    closed_at  TIMESTAMPTZ,
    UNIQUE(year, month)
);

-- 4. Bank accounts
CREATE TABLE bank_accounts (
    id             BIGSERIAL PRIMARY KEY,
    name           TEXT NOT NULL,
    bank_name      TEXT NOT NULL CHECK (bank_name IN ('BCA','Mandiri','BNI','BRI')),
    account_number TEXT NOT NULL,
    account_holder TEXT NOT NULL,
    purpose        TEXT NOT NULL CHECK (purpose IN ('penerimaan','pengeluaran','campuran')),
    default_coa_id BIGINT REFERENCES accounts(id),
    is_active      BOOLEAN NOT NULL DEFAULT true,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by     BIGINT REFERENCES users(id)
);

-- 5. Mapping rules (Phase 3 full UI, schema ready now)
CREATE TABLE mapping_rules (
    id              BIGSERIAL PRIMARY KEY,
    bank_account_id BIGINT NOT NULL REFERENCES bank_accounts(id),
    direction       TEXT CHECK (direction IN ('credit','debit','any')),
    keyword         TEXT,
    coa_id          BIGINT NOT NULL REFERENCES accounts(id),
    priority        INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 6. Journal entries (append-only — permissions set in 003)
CREATE TABLE journal_entries (
    id               BIGSERIAL PRIMARY KEY,
    entry_number     TEXT NOT NULL UNIQUE,
    fiscal_period_id BIGINT NOT NULL REFERENCES fiscal_periods(id),
    entry_date       DATE NOT NULL,
    description      TEXT NOT NULL,
    source           TEXT NOT NULL CHECK (source IN ('bank_upload','manual','opening_balance','closing','void')),
    source_ref_id    BIGINT,
    is_void          BOOLEAN NOT NULL DEFAULT false,
    void_reason      TEXT,
    void_entry_id    BIGINT REFERENCES journal_entries(id),
    created_by       BIGINT NOT NULL REFERENCES users(id),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 7. Journal lines (append-only)
CREATE TABLE journal_lines (
    id               BIGSERIAL PRIMARY KEY,
    journal_entry_id BIGINT NOT NULL REFERENCES journal_entries(id),
    account_id       BIGINT NOT NULL REFERENCES accounts(id),
    amount           NUMERIC(20,2) NOT NULL CHECK (amount > 0),
    side             TEXT NOT NULL CHECK (side IN ('debit','credit')),
    description      TEXT,
    line_order       INT NOT NULL DEFAULT 0
);

-- 8. Raw transactions (staging; fingerprint column is Phase 1 constraint)
CREATE TABLE raw_transactions (
    id               BIGSERIAL PRIMARY KEY,
    bank_account_id  BIGINT NOT NULL REFERENCES bank_accounts(id),
    transaction_date DATE NOT NULL,
    description      TEXT NOT NULL,
    amount           NUMERIC(20,2) NOT NULL,
    direction        TEXT NOT NULL CHECK (direction IN ('debit','credit')),
    balance_after    NUMERIC(20,2),
    reference        TEXT,
    fingerprint      TEXT NOT NULL,
    status           TEXT NOT NULL DEFAULT 'pending'
                     CHECK (status IN ('pending','suggested','approved','rejected','posted','skipped')),
    journal_entry_id BIGINT REFERENCES journal_entries(id),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(fingerprint)
);

-- 9. Audit log — cross-cutting requirement: all write operations logged with who/when/what
CREATE TABLE audit_log (
    id          BIGSERIAL PRIMARY KEY,
    table_name  TEXT NOT NULL,
    operation   TEXT NOT NULL CHECK (operation IN ('INSERT','UPDATE','DELETE')),
    record_id   BIGINT,
    user_id     BIGINT REFERENCES users(id),
    changed_data JSONB,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_accounts_parent    ON accounts(parent_id);
CREATE INDEX idx_accounts_code      ON accounts(code);
CREATE INDEX idx_bank_accounts_purpose ON bank_accounts(purpose);
CREATE INDEX idx_journal_entries_period ON journal_entries(fiscal_period_id);
CREATE INDEX idx_journal_entries_date   ON journal_entries(entry_date DESC);
CREATE INDEX idx_journal_lines_entry    ON journal_lines(journal_entry_id);
CREATE INDEX idx_journal_lines_account  ON journal_lines(account_id);
CREATE INDEX idx_raw_tx_bank_date       ON raw_transactions(bank_account_id, transaction_date DESC);
CREATE INDEX idx_raw_tx_fingerprint     ON raw_transactions(fingerprint);
CREATE INDEX idx_audit_log_table        ON audit_log(table_name, created_at DESC);
CREATE INDEX idx_audit_log_user         ON audit_log(user_id, created_at DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS audit_log;
DROP TABLE IF EXISTS raw_transactions;
DROP TABLE IF EXISTS journal_lines;
DROP TABLE IF EXISTS journal_entries;
DROP TABLE IF EXISTS mapping_rules;
DROP TABLE IF EXISTS bank_accounts;
DROP TABLE IF EXISTS fiscal_periods;
DROP TABLE IF EXISTS accounts;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
