-- =============================================================
-- ORA ERP  –  Analytics Schema (ClickHouse)
-- These are ClickHouse CREATE TABLE statements.
-- Engine: ReplicatedMergeTree for distributed + HA.
-- =============================================================

-- ─── ERP Events (raw event stream from Kafka) ────────────────
CREATE TABLE IF NOT EXISTS erp_events (
    event_id     UUID,
    event_time   DateTime,
    company_id   UUID,
    event_type   String,    -- sale_created|invoice_paid|stock_movement ...
    actor_id     UUID,
    payload      String,    -- JSON blob
    region       LowCardinality(String)
) ENGINE = ReplicatedMergeTree('/clickhouse/tables/{shard}/erp_events', '{replica}')
PARTITION BY toYYYYMM(event_time)
ORDER BY (company_id, event_time, event_type);

-- ─── Sales Facts ─────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS fact_sales (
    order_date   Date,
    company_id   UUID,
    product_id   UUID,
    partner_id   UUID,
    assigned_to  UUID,
    quantity     Float64,
    unit_price   Float64,
    line_total   Float64,
    discount_pct Float64,
    tax_amount   Float64
) ENGINE = ReplicatedMergeTree('/clickhouse/tables/{shard}/fact_sales', '{replica}')
PARTITION BY toYYYYMM(order_date)
ORDER BY (company_id, order_date, product_id);

-- ─── Inventory Movements Fact ────────────────────────────────
CREATE TABLE IF NOT EXISTS fact_stock_movements (
    moved_at       DateTime,
    company_id     UUID,
    warehouse_id   UUID,
    product_id     UUID,
    movement_type  LowCardinality(String),
    quantity       Float64,
    unit_cost      Float64
) ENGINE = ReplicatedMergeTree('/clickhouse/tables/{shard}/fact_stock_movements', '{replica}')
PARTITION BY toYYYYMM(moved_at)
ORDER BY (company_id, product_id, moved_at);

-- ─── Financial Transactions Fact ─────────────────────────────
CREATE TABLE IF NOT EXISTS fact_financial_txns (
    txn_date      Date,
    company_id    UUID,
    account_id    UUID,
    account_type  LowCardinality(String),
    debit         Float64,
    credit        Float64,
    entry_id      UUID
) ENGINE = ReplicatedMergeTree('/clickhouse/tables/{shard}/fact_financial_txns', '{replica}')
PARTITION BY toYYYYMM(txn_date)
ORDER BY (company_id, account_id, txn_date);

-- ─── AI Feature Store ────────────────────────────────────────
-- Pre-aggregated features consumed by Python ML pipelines
CREATE TABLE IF NOT EXISTS ai_feature_sales_daily (
    snapshot_date     Date,
    company_id        UUID,
    product_id        UUID,
    total_quantity    Float64,
    total_revenue     Float64,
    order_count       UInt32,
    avg_discount      Float64,
    rolling_7d_qty    Float64,
    rolling_30d_qty   Float64
) ENGINE = ReplacingMergeTree(snapshot_date)
PARTITION BY toYYYYMM(snapshot_date)
ORDER BY (company_id, product_id, snapshot_date);

CREATE TABLE IF NOT EXISTS ai_feature_inventory_daily (
    snapshot_date     Date,
    company_id        UUID,
    product_id        UUID,
    warehouse_id      UUID,
    qty_on_hand       Float64,
    qty_consumed_7d   Float64,
    qty_consumed_30d  Float64,
    days_of_stock     Float64
) ENGINE = ReplacingMergeTree(snapshot_date)
PARTITION BY toYYYYMM(snapshot_date)
ORDER BY (company_id, product_id, warehouse_id, snapshot_date);
