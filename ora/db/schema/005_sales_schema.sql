-- =============================================================
-- ORA ERP  –  Sales Module Schema
-- =============================================================

-- ─── Partners (Customers / Vendors) ─────────────────────────
CREATE TABLE IF NOT EXISTS partners (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    code           STRING      NOT NULL,
    name           STRING      NOT NULL,
    partner_type   STRING      NOT NULL DEFAULT 'customer', -- customer|vendor|both
    email          STRING,
    phone          STRING,
    address        JSONB,
    tax_id         STRING,
    credit_limit   DECIMAL(18,2) NOT NULL DEFAULT 0,
    currency_code  STRING(3)   NOT NULL DEFAULT 'USD',
    is_active      BOOL        NOT NULL DEFAULT true,
    tags           JSONB       NOT NULL DEFAULT '[]',
    metadata       JSONB       NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, code)
);

CREATE INDEX IF NOT EXISTS idx_partners_company ON partners (company_id);
CREATE INDEX IF NOT EXISTS idx_partners_type    ON partners (company_id, partner_type);

-- ─── Quotations / Sales Orders ───────────────────────────────
CREATE TABLE IF NOT EXISTS sale_orders (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    order_number   STRING      NOT NULL,
    partner_id     UUID        NOT NULL REFERENCES partners(id),
    assigned_to    UUID        REFERENCES users(id),
    order_date     DATE        NOT NULL,
    expiry_date    DATE,
    status         STRING      NOT NULL DEFAULT 'draft', -- draft|confirmed|delivered|invoiced|cancelled
    subtotal       DECIMAL(18,2) NOT NULL DEFAULT 0,
    tax_amount     DECIMAL(18,2) NOT NULL DEFAULT 0,
    discount_amount DECIMAL(18,2) NOT NULL DEFAULT 0,
    total_amount   DECIMAL(18,2) NOT NULL DEFAULT 0,
    currency_code  STRING(3)   NOT NULL DEFAULT 'USD',
    notes          STRING,
    source         STRING,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, order_number)
);

CREATE INDEX IF NOT EXISTS idx_so_company  ON sale_orders (company_id, order_date DESC);
CREATE INDEX IF NOT EXISTS idx_so_partner  ON sale_orders (partner_id);
CREATE INDEX IF NOT EXISTS idx_so_status   ON sale_orders (company_id, status);

-- ─── Sale Order Lines ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS sale_order_lines (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id       UUID        NOT NULL REFERENCES sale_orders(id) ON DELETE CASCADE,
    product_id     UUID        NOT NULL REFERENCES products(id),
    description    STRING,
    quantity       DECIMAL(18,4) NOT NULL DEFAULT 1,
    unit_price     DECIMAL(18,2) NOT NULL DEFAULT 0,
    discount_pct   DECIMAL(6,4)  NOT NULL DEFAULT 0,
    tax_rate       DECIMAL(6,4)  NOT NULL DEFAULT 0,
    line_total     DECIMAL(18,2) NOT NULL DEFAULT 0,
    delivered_qty  DECIMAL(18,4) NOT NULL DEFAULT 0,
    invoiced_qty   DECIMAL(18,4) NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sol_order   ON sale_order_lines (order_id);
CREATE INDEX IF NOT EXISTS idx_sol_product ON sale_order_lines (product_id);

-- ─── CRM Pipeline Stages ─────────────────────────────────────
CREATE TABLE IF NOT EXISTS crm_stages (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    name           STRING      NOT NULL,
    sequence       INT         NOT NULL DEFAULT 10,
    probability    DECIMAL(5,2) NOT NULL DEFAULT 0.0,
    is_won         BOOL        NOT NULL DEFAULT false,
    is_lost        BOOL        NOT NULL DEFAULT false,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, name)
);

-- ─── CRM Opportunities ───────────────────────────────────────
CREATE TABLE IF NOT EXISTS opportunities (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    stage_id       UUID        NOT NULL REFERENCES crm_stages(id),
    partner_id     UUID        REFERENCES partners(id),
    assigned_to    UUID        REFERENCES users(id),
    title          STRING      NOT NULL,
    expected_revenue DECIMAL(18,2) NOT NULL DEFAULT 0,
    probability    DECIMAL(5,2) NOT NULL DEFAULT 0.0,
    close_date     DATE,
    status         STRING      NOT NULL DEFAULT 'open', -- open|won|lost
    lost_reason    STRING,
    source         STRING,
    notes          STRING,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_opp_company ON opportunities (company_id);
CREATE INDEX IF NOT EXISTS idx_opp_stage   ON opportunities (stage_id);
CREATE INDEX IF NOT EXISTS idx_opp_user    ON opportunities (assigned_to);

-- ─── Activity Log (calls, meetings, emails) ──────────────────
CREATE TABLE IF NOT EXISTS activities (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    related_type   STRING      NOT NULL, -- opportunity|partner|sale_order
    related_id     UUID        NOT NULL,
    activity_type  STRING      NOT NULL, -- call|email|meeting|note
    summary        STRING,
    done_by        UUID        REFERENCES users(id),
    done_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_activities_related ON activities (related_type, related_id);
CREATE INDEX IF NOT EXISTS idx_activities_company ON activities (company_id, done_at DESC);
