-- ═══════════════════════════════════════════════════════════════
-- ORA ERP – Phase 1 Seed Data
-- Safe to re-run (ON CONFLICT DO NOTHING / UPDATE)
-- ═══════════════════════════════════════════════════════════════

-- ── Companies ───────────────────────────────────────────────
INSERT INTO companies (id, code, name, timezone, currency_code, is_active)
VALUES
  ('3f2c1b0a-0000-0000-0000-000000000001', 'DEMO',  'Demo Company',     'UTC',               'USD', TRUE),
  ('3f2c1b0a-0000-0000-0000-000000000002', 'ACME',  'ACME Corporation', 'America/New_York',  'USD', TRUE),
  ('3f2c1b0a-0000-0000-0000-000000000003', 'EU01',  'ORA Europe GmbH',  'Europe/Berlin',     'EUR', TRUE)
ON CONFLICT (code) DO NOTHING;

-- ── Roles ───────────────────────────────────────────────────
-- company_id = DEMO
INSERT INTO roles (id, company_id, name, permissions) VALUES
  ('a0000001-0000-0000-0000-000000000001', '3f2c1b0a-0000-0000-0000-000000000001', 'admin',
    '{"all": true}'::jsonb),
  ('a0000001-0000-0000-0000-000000000002', '3f2c1b0a-0000-0000-0000-000000000001', 'accountant',
    '{"finance": ["read","write"], "reports": ["read"]}'::jsonb),
  ('a0000001-0000-0000-0000-000000000003', '3f2c1b0a-0000-0000-0000-000000000001', 'hr_manager',
    '{"hr": ["read","write"], "reports": ["read"]}'::jsonb),
  ('a0000001-0000-0000-0000-000000000004', '3f2c1b0a-0000-0000-0000-000000000001', 'sales_rep',
    '{"sales": ["read","write"], "crm": ["read","write"]}'::jsonb),
  ('a0000001-0000-0000-0000-000000000005', '3f2c1b0a-0000-0000-0000-000000000001', 'warehouse',
    '{"inventory": ["read","write"]}'::jsonb)
ON CONFLICT (id) DO NOTHING;

-- ── Users ───────────────────────────────────────────────────
-- Passwords are bcrypt hashes of "demo1234"
INSERT INTO users (id, company_id, role_id, email, password_hash, full_name, is_active) VALUES
  ('cccc0001-0000-0000-0000-000000000001', '3f2c1b0a-0000-0000-0000-000000000001', 'a0000001-0000-0000-0000-000000000001',
    'admin@demo.ora',
    '$2b$12$YKMuUbWe5YuD2nJh3P8peuAyN8qV1wZa8Xe1M5TpEz9hJbjF5LKJy',
    'System Admin', TRUE),
  ('cccc0001-0000-0000-0000-000000000002', '3f2c1b0a-0000-0000-0000-000000000001', 'a0000001-0000-0000-0000-000000000002',
    'accountant@demo.ora',
    '$2b$12$YKMuUbWe5YuD2nJh3P8peuAyN8qV1wZa8Xe1M5TpEz9hJbjF5LKJy',
    'Alice Finance', TRUE),
  ('cccc0001-0000-0000-0000-000000000003', '3f2c1b0a-0000-0000-0000-000000000001', 'a0000001-0000-0000-0000-000000000003',
    'hr@demo.ora',
    '$2b$12$YKMuUbWe5YuD2nJh3P8peuAyN8qV1wZa8Xe1M5TpEz9hJbjF5LKJy',
    'Bob HR', TRUE),
  ('cccc0001-0000-0000-0000-000000000004', '3f2c1b0a-0000-0000-0000-000000000001', 'a0000001-0000-0000-0000-000000000004',
    'sales@demo.ora',
    '$2b$12$YKMuUbWe5YuD2nJh3P8peuAyN8qV1wZa8Xe1M5TpEz9hJbjF5LKJy',
    'Carol Sales', TRUE),
  ('cccc0001-0000-0000-0000-000000000005', '3f2c1b0a-0000-0000-0000-000000000001', 'a0000001-0000-0000-0000-000000000005',
    'warehouse@demo.ora',
    '$2b$12$YKMuUbWe5YuD2nJh3P8peuAyN8qV1wZa8Xe1M5TpEz9hJbjF5LKJy',
    'Dave Warehouse', TRUE)
ON CONFLICT (email) DO NOTHING;

-- ── Module registry ─────────────────────────────────────────
INSERT INTO module_registry (company_id, module_name, is_active, version) VALUES
  ('3f2c1b0a-0000-0000-0000-000000000001', 'finance',   TRUE, '1.0.0'),
  ('3f2c1b0a-0000-0000-0000-000000000001', 'hr',        TRUE, '1.0.0'),
  ('3f2c1b0a-0000-0000-0000-000000000001', 'inventory', TRUE, '1.0.0'),
  ('3f2c1b0a-0000-0000-0000-000000000001', 'sales',     TRUE, '1.0.0'),
  ('3f2c1b0a-0000-0000-0000-000000000001', 'ai',        TRUE, '1.0.0')
ON CONFLICT (company_id, module_name) DO NOTHING;

-- ── Settings ────────────────────────────────────────────────
INSERT INTO settings (company_id, key, value) VALUES
  ('3f2c1b0a-0000-0000-0000-000000000001', 'finance.default_currency',    '"USD"'),
  ('3f2c1b0a-0000-0000-0000-000000000001', 'finance.fiscal_year_start',   '"01-01"'),
  ('3f2c1b0a-0000-0000-0000-000000000001', 'inventory.low_stock_alert',   'true'),
  ('3f2c1b0a-0000-0000-0000-000000000001', 'ai.sales_forecast_horizon',   '30'),
  ('3f2c1b0a-0000-0000-0000-000000000001', 'ai.anomaly_contamination',    '0.05')
ON CONFLICT (company_id, key) DO UPDATE SET value = EXCLUDED.value;

-- ── Finance: chart of accounts (DEMO) ───────────────────────
INSERT INTO accounts (id, company_id, code, name, account_type, is_active) VALUES
  ('f0000001-0000-0000-0000-000000000001', '3f2c1b0a-0000-0000-0000-000000000001', '1000', 'Cash',                    'asset',     TRUE),
  ('f0000001-0000-0000-0000-000000000002', '3f2c1b0a-0000-0000-0000-000000000001', '1200', 'Accounts Receivable',     'asset',     TRUE),
  ('f0000001-0000-0000-0000-000000000003', '3f2c1b0a-0000-0000-0000-000000000001', '2000', 'Accounts Payable',        'liability', TRUE),
  ('f0000001-0000-0000-0000-000000000004', '3f2c1b0a-0000-0000-0000-000000000001', '3000', 'Owner Equity',            'equity',    TRUE),
  ('f0000001-0000-0000-0000-000000000005', '3f2c1b0a-0000-0000-0000-000000000001', '4000', 'Sales Revenue',           'revenue',   TRUE),
  ('f0000001-0000-0000-0000-000000000006', '3f2c1b0a-0000-0000-0000-000000000001', '5000', 'Cost of Goods Sold',      'expense',   TRUE),
  ('f0000001-0000-0000-0000-000000000007', '3f2c1b0a-0000-0000-0000-000000000001', '6000', 'Operating Expenses',      'expense',   TRUE),
  ('f0000001-0000-0000-0000-000000000008', '3f2c1b0a-0000-0000-0000-000000000001', '1500', 'Inventory Asset',         'asset',     TRUE)
ON CONFLICT (company_id, code) DO NOTHING;

-- ── HR: departments ─────────────────────────────────────────
INSERT INTO departments (id, company_id, name) VALUES
  ('d0000001-0000-0000-0000-000000000001', '3f2c1b0a-0000-0000-0000-000000000001', 'Engineering'),
  ('d0000001-0000-0000-0000-000000000002', '3f2c1b0a-0000-0000-0000-000000000001', 'Finance'),
  ('d0000001-0000-0000-0000-000000000003', '3f2c1b0a-0000-0000-0000-000000000001', 'Human Resources'),
  ('d0000001-0000-0000-0000-000000000004', '3f2c1b0a-0000-0000-0000-000000000001', 'Sales'),
  ('d0000001-0000-0000-0000-000000000005', '3f2c1b0a-0000-0000-0000-000000000001', 'Warehouse & Logistics')
ON CONFLICT DO NOTHING;

-- ── Inventory: warehouse + categories ───────────────────────
INSERT INTO warehouses (id, company_id, code, name, is_active) VALUES
  ('bbbb0001-0000-0000-0000-000000000001', '3f2c1b0a-0000-0000-0000-000000000001', 'WH-MAIN', 'Main Warehouse',  TRUE),
  ('bbbb0001-0000-0000-0000-000000000002', '3f2c1b0a-0000-0000-0000-000000000001', 'WH-EAST', 'East Coast Store', TRUE)
ON CONFLICT (company_id, code) DO NOTHING;

INSERT INTO product_categories (id, company_id, name) VALUES
  ('e0000001-0000-0000-0000-000000000001', '3f2c1b0a-0000-0000-0000-000000000001', 'Electronics'),
  ('e0000001-0000-0000-0000-000000000002', '3f2c1b0a-0000-0000-0000-000000000001', 'Office Supplies'),
  ('e0000001-0000-0000-0000-000000000003', '3f2c1b0a-0000-0000-0000-000000000001', 'Software Licences')
ON CONFLICT DO NOTHING;

INSERT INTO products (id, company_id, category_id, sku, name, unit_of_measure, sale_price, cost_price, reorder_point, reorder_qty, is_active) VALUES
  ('aaaa0001-0000-0000-0000-000000000001', '3f2c1b0a-0000-0000-0000-000000000001', 'e0000001-0000-0000-0000-000000000001',
  'LAPTOP-PRO-15', 'Laptop Pro 15"', 'unit', 1299.00, 950.00, 10, 25, TRUE),
  ('aaaa0001-0000-0000-0000-000000000002', '3f2c1b0a-0000-0000-0000-000000000001', 'e0000001-0000-0000-0000-000000000001',
  'MOUSE-ERGO',    'Ergonomic Mouse',  'unit',   24.99,   8.50,  50, 100, TRUE),
  ('aaaa0001-0000-0000-0000-000000000003', '3f2c1b0a-0000-0000-0000-000000000001', 'e0000001-0000-0000-0000-000000000002',
  'PAPER-A4-500',  'A4 Paper 500 Sht','ream',    8.99,    4.20, 200, 500, TRUE)
ON CONFLICT (company_id, sku) DO NOTHING;

-- Opening stock
INSERT INTO stock (id, company_id, warehouse_id, product_id, quantity_on_hand, quantity_reserved) VALUES
  (gen_random_uuid(), '3f2c1b0a-0000-0000-0000-000000000001', 'bbbb0001-0000-0000-0000-000000000001', 'aaaa0001-0000-0000-0000-000000000001', 42, 0),
  (gen_random_uuid(), '3f2c1b0a-0000-0000-0000-000000000001', 'bbbb0001-0000-0000-0000-000000000001', 'aaaa0001-0000-0000-0000-000000000002', 310, 0),
  (gen_random_uuid(), '3f2c1b0a-0000-0000-0000-000000000001', 'bbbb0001-0000-0000-0000-000000000001', 'aaaa0001-0000-0000-0000-000000000003', 800, 0)
ON CONFLICT (company_id, warehouse_id, product_id) DO NOTHING;

-- ── Sales: CRM stages ───────────────────────────────────────
INSERT INTO crm_stages (id, company_id, name, sequence, probability) VALUES
  ('50000001-0000-0000-0000-000000000001', '3f2c1b0a-0000-0000-0000-000000000001', 'Lead',        10, 0.10),
  ('50000001-0000-0000-0000-000000000002', '3f2c1b0a-0000-0000-0000-000000000001', 'Qualified',   20, 0.25),
  ('50000001-0000-0000-0000-000000000003', '3f2c1b0a-0000-0000-0000-000000000001', 'Proposal',    30, 0.50),
  ('50000001-0000-0000-0000-000000000004', '3f2c1b0a-0000-0000-0000-000000000001', 'Negotiation', 40, 0.75),
  ('50000001-0000-0000-0000-000000000005', '3f2c1b0a-0000-0000-0000-000000000001', 'Won',         50, 1.00),
  ('50000001-0000-0000-0000-000000000006', '3f2c1b0a-0000-0000-0000-000000000001', 'Lost',        60, 0.00)
ON CONFLICT DO NOTHING;
