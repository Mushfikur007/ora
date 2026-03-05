-- =============================================================
-- ORA ERP  –  Phase 1: Core Base Schema
-- Database: CockroachDB  (multi-tenant, distributed)
-- Naming: snake_case, UUID PKs, timestamptz everywhere
-- =============================================================

-- ─────────────────────────────────────────────────────────────
-- COMPANY  (one row per tenant / subsidiary)
-- ─────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS companies (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    code           STRING      UNIQUE NOT NULL,
    name           STRING      NOT NULL,
    legal_name     STRING,
    timezone       STRING      NOT NULL DEFAULT 'UTC',
    currency_code  STRING(3)   NOT NULL DEFAULT 'USD',
    country_code   STRING(2),
    address        JSONB,
    logo_url       STRING,
    is_active      BOOL        NOT NULL DEFAULT true,
    parent_id      UUID        REFERENCES companies(id),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_companies_parent ON companies (parent_id);

-- ─────────────────────────────────────────────────────────────
-- ROLE
-- ─────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS roles (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    name           STRING      NOT NULL,
    permissions    JSONB       NOT NULL DEFAULT '{}',
    is_system_role BOOL        NOT NULL DEFAULT false,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, name)
);

CREATE INDEX IF NOT EXISTS idx_roles_company ON roles (company_id);

-- ─────────────────────────────────────────────────────────────
-- USER
-- ─────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS users (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    role_id        UUID        REFERENCES roles(id),
    email          STRING      UNIQUE NOT NULL,
    full_name      STRING      NOT NULL,
    password_hash  STRING      NOT NULL,
    avatar_url     STRING,
    locale         STRING      NOT NULL DEFAULT 'en',
    is_active      BOOL        NOT NULL DEFAULT true,
    last_login_at  TIMESTAMPTZ,
    metadata       JSONB       NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_users_company ON users (company_id);
CREATE INDEX IF NOT EXISTS idx_users_role    ON users (role_id);
CREATE INDEX IF NOT EXISTS idx_users_email   ON users (email);

-- ─────────────────────────────────────────────────────────────
-- SESSION  (also mirrored in Redis for sub-ms auth checks)
-- ─────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS sessions (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_id     UUID        NOT NULL REFERENCES companies(id),
    token_hash     STRING      UNIQUE NOT NULL,
    ip_address     STRING,
    user_agent     STRING,
    expires_at     TIMESTAMPTZ NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sessions_user    ON sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires ON sessions (expires_at);

-- ─────────────────────────────────────────────────────────────
-- MODULE REGISTRY
-- ─────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS module_registry (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    module_name    STRING      NOT NULL,
    version        STRING      NOT NULL DEFAULT '1.0.0',
    is_active      BOOL        NOT NULL DEFAULT true,
    config         JSONB       NOT NULL DEFAULT '{}',
    installed_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, module_name)
);

CREATE INDEX IF NOT EXISTS idx_modreg_company ON module_registry (company_id);

-- ─────────────────────────────────────────────────────────────
-- SETTINGS  (key-value per company)
-- ─────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS settings (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    key            STRING      NOT NULL,
    value          JSONB       NOT NULL DEFAULT 'null',
    is_public      BOOL        NOT NULL DEFAULT false,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, key)
);

-- ─────────────────────────────────────────────────────────────
-- AUDIT LOG  (immutable ledger)
-- ─────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS audit_logs (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id),
    actor_id       UUID        REFERENCES users(id),
    action         STRING      NOT NULL,
    resource_type  STRING      NOT NULL,
    resource_id    UUID,
    diff           JSONB,
    ip_address     STRING,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_auditlog_company  ON audit_logs (company_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_auditlog_resource ON audit_logs (resource_type, resource_id);
