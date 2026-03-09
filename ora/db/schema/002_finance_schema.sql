-- =============================================================
-- ORA ERP  –  Finance Module Schema
-- =============================================================

-- ─── Chart of Accounts ───────────────────────────────────────
CREATE TABLE IF NOT EXISTS accounts (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    code           STRING      NOT NULL,
    name           STRING      NOT NULL,
    account_type   STRING      NOT NULL, -- asset|liability|equity|revenue|expense
    currency_code  STRING(3)   NOT NULL DEFAULT 'USD',
    parent_id      UUID        REFERENCES accounts(id),
    is_active      BOOL        NOT NULL DEFAULT true,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, code)
);

CREATE INDEX IF NOT EXISTS idx_accounts_company ON accounts (company_id);

-- ─── Journal Entries ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS journal_entries (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    reference      STRING      NOT NULL,
    description    STRING,
    entry_date     DATE        NOT NULL,
    posted_by      UUID        REFERENCES users(id),
    status         STRING      NOT NULL DEFAULT 'draft', -- draft|posted|cancelled
    total_debit    DECIMAL(18,2) NOT NULL DEFAULT 0,
    total_credit   DECIMAL(18,2) NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, reference)
);

CREATE INDEX IF NOT EXISTS idx_je_company_date ON journal_entries (company_id, entry_date DESC);

-- ─── Journal Entry Lines ─────────────────────────────────────
CREATE TABLE IF NOT EXISTS journal_entry_lines (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    entry_id       UUID        NOT NULL REFERENCES journal_entries(id) ON DELETE CASCADE,
    account_id     UUID        NOT NULL REFERENCES accounts(id),
    debit          DECIMAL(18,2) NOT NULL DEFAULT 0,
    credit         DECIMAL(18,2) NOT NULL DEFAULT 0,
    description    STRING,
    partner_id     UUID,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_jel_entry   ON journal_entry_lines (entry_id);
CREATE INDEX IF NOT EXISTS idx_jel_account ON journal_entry_lines (account_id);

-- ─── Invoices ────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS invoices (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    invoice_number STRING      NOT NULL,
    invoice_type   STRING      NOT NULL, -- customer|vendor
    partner_id     UUID        NOT NULL,
    issue_date     DATE        NOT NULL,
    due_date       DATE,
    currency_code  STRING(3)   NOT NULL DEFAULT 'USD',
    subtotal       DECIMAL(18,2) NOT NULL DEFAULT 0,
    tax_amount     DECIMAL(18,2) NOT NULL DEFAULT 0,
    total_amount   DECIMAL(18,2) NOT NULL DEFAULT 0,
    paid_amount    DECIMAL(18,2) NOT NULL DEFAULT 0,
    status         STRING      NOT NULL DEFAULT 'draft', -- draft|open|paid|cancelled
    journal_entry_id UUID      REFERENCES journal_entries(id),
    notes          STRING,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, invoice_number)
);

CREATE INDEX IF NOT EXISTS idx_invoices_company  ON invoices (company_id, issue_date DESC);
CREATE INDEX IF NOT EXISTS idx_invoices_partner  ON invoices (partner_id);
CREATE INDEX IF NOT EXISTS idx_invoices_status   ON invoices (company_id, status);

-- ─── Invoice Lines ───────────────────────────────────────────
CREATE TABLE IF NOT EXISTS invoice_lines (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id     UUID        NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    description    STRING      NOT NULL,
    quantity       DECIMAL(18,4) NOT NULL DEFAULT 1,
    unit_price     DECIMAL(18,2) NOT NULL DEFAULT 0,
    tax_rate       DECIMAL(6,4)  NOT NULL DEFAULT 0,
    line_total     DECIMAL(18,2) NOT NULL DEFAULT 0,
    account_id     UUID        REFERENCES accounts(id),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_invlines_invoice ON invoice_lines (invoice_id);

-- ─── Payments ────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS payments (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    invoice_id     UUID        REFERENCES invoices(id),
    payment_date   DATE        NOT NULL,
    amount         DECIMAL(18,2) NOT NULL,
    currency_code  STRING(3)   NOT NULL DEFAULT 'USD',
    method         STRING      NOT NULL DEFAULT 'bank_transfer',
    reference      STRING,
    status         STRING      NOT NULL DEFAULT 'pending',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_payments_company  ON payments (company_id, payment_date DESC);
CREATE INDEX IF NOT EXISTS idx_payments_invoice  ON payments (invoice_id);

-- ─── Budgets ─────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS budgets (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    account_id     UUID        NOT NULL REFERENCES accounts(id),
    fiscal_year    INT         NOT NULL,
    period_month   INT         NOT NULL CHECK (period_month BETWEEN 1 AND 12),
    planned_amount DECIMAL(18,2) NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, account_id, fiscal_year, period_month)
);
