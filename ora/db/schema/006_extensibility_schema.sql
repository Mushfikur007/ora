-- =============================================================
-- ORA ERP  –  Phase 4: Extensibility & Plugin System
-- =============================================================

-- ─── User Modules (custom modules / plugins) ────────────────
CREATE TABLE IF NOT EXISTS user_modules (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    module_name    STRING      NOT NULL,
    module_code    TEXT        NOT NULL,
    version        STRING      NOT NULL DEFAULT '1.0.0',
    status         STRING      NOT NULL DEFAULT 'draft',  -- draft|active|disabled|error
    sandbox_image  STRING,
    config         JSONB       NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, module_name)
);

CREATE INDEX IF NOT EXISTS idx_usermod_company ON user_modules (company_id);
CREATE INDEX IF NOT EXISTS idx_usermod_user    ON user_modules (user_id);
CREATE INDEX IF NOT EXISTS idx_usermod_status  ON user_modules (status);

-- ─── Module Events (event bus persistence) ───────────────────
CREATE TABLE IF NOT EXISTS module_events (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    module_id      UUID        NOT NULL REFERENCES user_modules(id) ON DELETE CASCADE,
    event_name     STRING      NOT NULL,
    payload        JSONB       NOT NULL DEFAULT '{}',
    status         STRING      NOT NULL DEFAULT 'pending', -- pending|processing|processed|failed
    error_message  STRING,
    retry_count    INT         NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at   TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_modevt_module ON module_events (module_id);
CREATE INDEX IF NOT EXISTS idx_modevt_status ON module_events (status, created_at);
CREATE INDEX IF NOT EXISTS idx_modevt_name   ON module_events (event_name);

-- ─── Ledger (simplified general ledger view for Phase 2) ─────
CREATE TABLE IF NOT EXISTS ledger (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    account_id     UUID        NOT NULL REFERENCES accounts(id),
    journal_entry_id UUID      REFERENCES journal_entries(id),
    debit          DECIMAL(18,2) NOT NULL DEFAULT 0,
    credit         DECIMAL(18,2) NOT NULL DEFAULT 0,
    balance        DECIMAL(18,2) NOT NULL DEFAULT 0,
    description    STRING,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_ledger_company ON ledger (company_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ledger_account ON ledger (account_id);
