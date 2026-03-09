-- =============================================================
-- ORA ERP  –  Core ER Schema (CockroachDB)
-- Tables: users, modules, module_fields, module_data,
--         permissions, module_history
-- No ORM — all access is raw SQL.
-- =============================================================

-- ─── Users ───────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS users (
    id            STRING       PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
    username      STRING       UNIQUE NOT NULL,
    email         STRING       UNIQUE NOT NULL,
    password_hash STRING       NOT NULL,
    role          STRING       NOT NULL DEFAULT 'user',
    is_active     BOOL         NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_users_email    ON users (email);
CREATE INDEX IF NOT EXISTS idx_users_role     ON users (role);
CREATE INDEX IF NOT EXISTS idx_users_active   ON users (is_active);

-- ─── Modules ─────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS modules (
    id            STRING       PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
    name          STRING       UNIQUE NOT NULL,
    label         STRING       NOT NULL,
    description   STRING       NOT NULL DEFAULT '',
    is_active     BOOL         NOT NULL DEFAULT true,
    created_by    STRING       REFERENCES users(id),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_modules_name   ON modules (name);
CREATE INDEX IF NOT EXISTS idx_modules_active ON modules (is_active);

-- ─── Module Fields ───────────────────────────────────────────
CREATE TABLE IF NOT EXISTS module_fields (
    id            STRING       PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
    module_id     STRING       NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
    field_name    STRING       NOT NULL,
    field_type    STRING       NOT NULL,   -- string, int, float, bool, date, datetime, text, select, jsonb
    is_required   BOOL         NOT NULL DEFAULT false,
    default_value STRING,
    options       JSONB,                    -- for select/enum fields: ["opt1","opt2"]
    sort_order    INT          NOT NULL DEFAULT 0,
    UNIQUE (module_id, field_name)
);

CREATE INDEX IF NOT EXISTS idx_modfields_module ON module_fields (module_id);

-- ─── Module Data ─────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS module_data (
    id            STRING       PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
    module_id     STRING       NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
    data          JSONB        NOT NULL DEFAULT '{}',
    created_by    STRING       REFERENCES users(id),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_moddata_module  ON module_data (module_id);
CREATE INDEX IF NOT EXISTS idx_moddata_created ON module_data (created_at DESC);
-- GIN index for JSONB queries:
CREATE INVERTED INDEX IF NOT EXISTS idx_moddata_data ON module_data (data);

-- ─── Permissions ─────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS permissions (
    id            STRING       PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
    role          STRING       NOT NULL,
    module_id     STRING       NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
    can_create    BOOL         NOT NULL DEFAULT false,
    can_read      BOOL         NOT NULL DEFAULT false,
    can_update    BOOL         NOT NULL DEFAULT false,
    can_delete    BOOL         NOT NULL DEFAULT false,
    UNIQUE (role, module_id)
);

CREATE INDEX IF NOT EXISTS idx_perms_role   ON permissions (role);
CREATE INDEX IF NOT EXISTS idx_perms_module ON permissions (module_id);

-- ─── Module History (audit trail) ────────────────────────────
CREATE TABLE IF NOT EXISTS module_history (
    id            STRING       PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
    module_id     STRING       NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
    data_id       STRING       NOT NULL,
    action        STRING       NOT NULL,   -- create, update, delete
    changed_by    STRING       REFERENCES users(id),
    changed_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    old_data      JSONB,
    new_data      JSONB
);

CREATE INDEX IF NOT EXISTS idx_modhist_module ON module_history (module_id);
CREATE INDEX IF NOT EXISTS idx_modhist_data   ON module_history (data_id);
CREATE INDEX IF NOT EXISTS idx_modhist_time   ON module_history (changed_at DESC);
