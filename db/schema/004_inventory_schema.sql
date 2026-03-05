-- =============================================================
-- ORA ERP  –  Inventory Module Schema
-- =============================================================

-- ─── Warehouses ──────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS warehouses (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    code           STRING      NOT NULL,
    name           STRING      NOT NULL,
    address        JSONB,
    is_active      BOOL        NOT NULL DEFAULT true,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, code)
);

-- ─── Product Categories ──────────────────────────────────────
CREATE TABLE IF NOT EXISTS product_categories (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    name           STRING      NOT NULL,
    parent_id      UUID        REFERENCES product_categories(id),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, name)
);

-- ─── Products ────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS products (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    category_id    UUID        REFERENCES product_categories(id),
    sku            STRING      NOT NULL,
    name           STRING      NOT NULL,
    description    STRING,
    unit_of_measure STRING     NOT NULL DEFAULT 'unit',
    sale_price     DECIMAL(18,2) NOT NULL DEFAULT 0,
    cost_price     DECIMAL(18,2) NOT NULL DEFAULT 0,
    reorder_point  DECIMAL(18,4) NOT NULL DEFAULT 0,
    reorder_qty    DECIMAL(18,4) NOT NULL DEFAULT 0,
    is_active      BOOL        NOT NULL DEFAULT true,
    attributes     JSONB       NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, sku)
);

CREATE INDEX IF NOT EXISTS idx_products_company  ON products (company_id);
CREATE INDEX IF NOT EXISTS idx_products_category ON products (category_id);

-- ─── Stock (current levels) ──────────────────────────────────
CREATE TABLE IF NOT EXISTS stock (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    warehouse_id   UUID        NOT NULL REFERENCES warehouses(id) ON DELETE CASCADE,
    product_id     UUID        NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    quantity_on_hand  DECIMAL(18,4) NOT NULL DEFAULT 0,
    quantity_reserved DECIMAL(18,4) NOT NULL DEFAULT 0,
    quantity_available DECIMAL(18,4) GENERATED ALWAYS AS (quantity_on_hand - quantity_reserved) STORED,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, warehouse_id, product_id)
);

CREATE INDEX IF NOT EXISTS idx_stock_product   ON stock (product_id);
CREATE INDEX IF NOT EXISTS idx_stock_warehouse ON stock (warehouse_id);

-- ─── Stock Movements ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS stock_movements (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id),
    warehouse_id   UUID        NOT NULL REFERENCES warehouses(id),
    product_id     UUID        NOT NULL REFERENCES products(id),
    movement_type  STRING      NOT NULL, -- in|out|transfer|adjustment
    quantity       DECIMAL(18,4) NOT NULL,
    unit_cost      DECIMAL(18,2),
    reference_type STRING,    -- purchase_order|sale_order|adjustment
    reference_id   UUID,
    moved_by       UUID        REFERENCES users(id),
    moved_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    notes          STRING
);

CREATE INDEX IF NOT EXISTS idx_stockmv_product ON stock_movements (product_id, moved_at DESC);
CREATE INDEX IF NOT EXISTS idx_stockmv_company ON stock_movements (company_id, moved_at DESC);

-- ─── Purchase Orders ─────────────────────────────────────────
CREATE TABLE IF NOT EXISTS purchase_orders (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id     UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    po_number      STRING      NOT NULL,
    vendor_id      UUID        NOT NULL,
    order_date     DATE        NOT NULL,
    expected_date  DATE,
    status         STRING      NOT NULL DEFAULT 'draft',
    total_amount   DECIMAL(18,2) NOT NULL DEFAULT 0,
    notes          STRING,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, po_number)
);

CREATE TABLE IF NOT EXISTS purchase_order_lines (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    po_id          UUID        NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
    product_id     UUID        NOT NULL REFERENCES products(id),
    quantity       DECIMAL(18,4) NOT NULL,
    unit_price     DECIMAL(18,2) NOT NULL,
    received_qty   DECIMAL(18,4) NOT NULL DEFAULT 0,
    line_total     DECIMAL(18,2) NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_pol_po ON purchase_order_lines (po_id);
