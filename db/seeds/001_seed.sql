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
DO $$
DECLARE
  cid UUID := '3f2c1b0a-0000-0000-0000-000000000001';
BEGIN
  INSERT INTO roles (id, company_id, name, permissions) VALUES
    ('a0000001-0000-0000-0000-000000000001', cid, 'admin',
      '{"all": true}'::jsonb),
    ('a0000001-0000-0000-0000-000000000002', cid, 'accountant',
      '{"finance": ["read","write"], "reports": ["read"]}'::jsonb),
    ('a0000001-0000-0000-0000-000000000003', cid, 'hr_manager',
      '{"hr": ["read","write"], "reports": ["read"]}'::jsonb),
    ('a0000001-0000-0000-0000-000000000004', cid, 'sales_rep',
      '{"sales": ["read","write"], "crm": ["read","write"]}'::jsonb),
    ('a0000001-0000-0000-0000-000000000005', cid, 'warehouse',
      '{"inventory": ["read","write"]}'::jsonb)
  ON CONFLICT (id) DO NOTHING;
END $$;

-- ── Users ───────────────────────────────────────────────────
-- Passwords are bcrypt hashes of "demo1234"
DO $$
DECLARE
  cid      UUID := '3f2c1b0a-0000-0000-0000-000000000001';
  role_adm UUID := 'a0000001-0000-0000-0000-000000000001';
  role_acc UUID := 'a0000001-0000-0000-0000-000000000002';
  role_hr  UUID := 'a0000001-0000-0000-0000-000000000003';
  role_sal UUID := 'a0000001-0000-0000-0000-000000000004';
  role_wh  UUID := 'a0000001-0000-0000-0000-000000000005';
BEGIN
  INSERT INTO users (id, company_id, role_id, email, password_hash, full_name, is_active) VALUES
    ('cccc0001-0000-0000-0000-000000000001', cid, role_adm,
      'admin@demo.ora',
      '$2b$12$YKMuUbWe5YuD2nJh3P8peuAyN8qV1wZa8Xe1M5TpEz9hJbjF5LKJy',
      'System Admin', TRUE),
    ('cccc0001-0000-0000-0000-000000000002', cid, role_acc,
      'accountant@demo.ora',
      '$2b$12$YKMuUbWe5YuD2nJh3P8peuAyN8qV1wZa8Xe1M5TpEz9hJbjF5LKJy',
      'Alice Finance', TRUE),
    ('cccc0001-0000-0000-0000-000000000003', cid, role_hr,
      'hr@demo.ora',
      '$2b$12$YKMuUbWe5YuD2nJh3P8peuAyN8qV1wZa8Xe1M5TpEz9hJbjF5LKJy',
      'Bob HR', TRUE),
    ('cccc0001-0000-0000-0000-000000000004', cid, role_sal,
      'sales@demo.ora',
      '$2b$12$YKMuUbWe5YuD2nJh3P8peuAyN8qV1wZa8Xe1M5TpEz9hJbjF5LKJy',
      'Carol Sales', TRUE),
    ('cccc0001-0000-0000-0000-000000000005', cid, role_wh,
      'warehouse@demo.ora',
      '$2b$12$YKMuUbWe5YuD2nJh3P8peuAyN8qV1wZa8Xe1M5TpEz9hJbjF5LKJy',
      'Dave Warehouse', TRUE)
  ON CONFLICT (email) DO NOTHING;
END $$;

-- ── Module registry ─────────────────────────────────────────
DO $$
DECLARE cid UUID := '3f2c1b0a-0000-0000-0000-000000000001';
BEGIN
  INSERT INTO module_registry (company_id, module_name, is_enabled, version) VALUES
    (cid, 'finance',   TRUE, '1.0.0'),
    (cid, 'hr',        TRUE, '1.0.0'),
    (cid, 'inventory', TRUE, '1.0.0'),
    (cid, 'sales',     TRUE, '1.0.0'),
    (cid, 'ai',        TRUE, '1.0.0')
  ON CONFLICT (company_id, module_name) DO NOTHING;
END $$;

-- ── Settings ────────────────────────────────────────────────
DO $$
DECLARE cid UUID := '3f2c1b0a-0000-0000-0000-000000000001';
BEGIN
  INSERT INTO settings (company_id, key, value) VALUES
    (cid, 'finance.default_currency',    '"USD"'),
    (cid, 'finance.fiscal_year_start',   '"01-01"'),
    (cid, 'inventory.low_stock_alert',   'true'),
    (cid, 'ai.sales_forecast_horizon',   '30'),
    (cid, 'ai.anomaly_contamination',    '0.05')
  ON CONFLICT (company_id, key) DO UPDATE SET value = EXCLUDED.value;
END $$;

-- ── Finance: chart of accounts (DEMO) ───────────────────────
DO $$
DECLARE cid UUID := '3f2c1b0a-0000-0000-0000-000000000001';
BEGIN
  INSERT INTO accounts (id, company_id, code, name, account_type, is_active) VALUES
    ('f0000001-0000-0000-0000-000000000001', cid, '1000', 'Cash',                    'asset',     TRUE),
    ('f0000001-0000-0000-0000-000000000002', cid, '1200', 'Accounts Receivable',     'asset',     TRUE),
    ('f0000001-0000-0000-0000-000000000003', cid, '2000', 'Accounts Payable',        'liability', TRUE),
    ('f0000001-0000-0000-0000-000000000004', cid, '3000', 'Owner Equity',            'equity',    TRUE),
    ('f0000001-0000-0000-0000-000000000005', cid, '4000', 'Sales Revenue',           'revenue',   TRUE),
    ('f0000001-0000-0000-0000-000000000006', cid, '5000', 'Cost of Goods Sold',      'expense',   TRUE),
    ('f0000001-0000-0000-0000-000000000007', cid, '6000', 'Operating Expenses',      'expense',   TRUE),
    ('f0000001-0000-0000-0000-000000000008', cid, '1500', 'Inventory Asset',         'asset',     TRUE)
  ON CONFLICT (company_id, code) DO NOTHING;
END $$;

-- ── HR: departments ─────────────────────────────────────────
DO $$
DECLARE cid UUID := '3f2c1b0a-0000-0000-0000-000000000001';
BEGIN
  INSERT INTO departments (id, company_id, name) VALUES
    ('d0000001-0000-0000-0000-000000000001', cid, 'Engineering'),
    ('d0000001-0000-0000-0000-000000000002', cid, 'Finance'),
    ('d0000001-0000-0000-0000-000000000003', cid, 'Human Resources'),
    ('d0000001-0000-0000-0000-000000000004', cid, 'Sales'),
    ('d0000001-0000-0000-0000-000000000005', cid, 'Warehouse & Logistics')
  ON CONFLICT DO NOTHING;
END $$;

-- ── Inventory: warehouse + categories ───────────────────────
DO $$
DECLARE cid UUID := '3f2c1b0a-0000-0000-0000-000000000001';
BEGIN
  INSERT INTO warehouses (id, company_id, code, name, is_active) VALUES
    ('bbbb0001-0000-0000-0000-000000000001', cid, 'WH-MAIN', 'Main Warehouse',  TRUE),
    ('bbbb0001-0000-0000-0000-000000000002', cid, 'WH-EAST', 'East Coast Store', TRUE)
  ON CONFLICT (company_id, code) DO NOTHING;

  INSERT INTO product_categories (id, company_id, name) VALUES
    ('e0000001-0000-0000-0000-000000000001', cid, 'Electronics'),
    ('e0000001-0000-0000-0000-000000000002', cid, 'Office Supplies'),
    ('e0000001-0000-0000-0000-000000000003', cid, 'Software Licences')
  ON CONFLICT DO NOTHING;

  INSERT INTO products (id, company_id, category_id, sku, name, unit_of_measure, cost_price, list_price, reorder_point, reorder_qty, is_active) VALUES
    ('aaaa0001-0000-0000-0000-000000000001', cid, 'e0000001-0000-0000-0000-000000000001',
     'LAPTOP-PRO-15', 'Laptop Pro 15"', 'unit', 950.00, 1299.00, 10, 25, TRUE),
    ('aaaa0001-0000-0000-0000-000000000002', cid, 'e0000001-0000-0000-0000-000000000001',
     'MOUSE-ERGO',    'Ergonomic Mouse',  'unit',   8.50,   24.99,  50, 100, TRUE),
    ('aaaa0001-0000-0000-0000-000000000003', cid, 'e0000001-0000-0000-0000-000000000002',
     'PAPER-A4-500',  'A4 Paper 500 Sht','ream',    4.20,    8.99, 200, 500, TRUE)
  ON CONFLICT (company_id, sku) DO NOTHING;

  -- Opening stock
  INSERT INTO stock (id, company_id, warehouse_id, product_id, quantity_on_hand, quantity_reserved) VALUES
    (gen_random_uuid(), cid, 'bbbb0001-0000-0000-0000-000000000001', 'aaaa0001-0000-0000-0000-000000000001', 42, 0),
    (gen_random_uuid(), cid, 'bbbb0001-0000-0000-0000-000000000001', 'aaaa0001-0000-0000-0000-000000000002', 310, 0),
    (gen_random_uuid(), cid, 'bbbb0001-0000-0000-0000-000000000001', 'aaaa0001-0000-0000-0000-000000000003', 800, 0)
  ON CONFLICT (company_id, warehouse_id, product_id) DO NOTHING;
END $$;

-- ── Sales: CRM stages ───────────────────────────────────────
DO $$
DECLARE cid UUID := '3f2c1b0a-0000-0000-0000-000000000001';
BEGIN
  INSERT INTO crm_stages (id, company_id, name, sequence, probability) VALUES
    ('s0000001-0000-0000-0000-000000000001', cid, 'Lead',        10, 0.10),
    ('s0000001-0000-0000-0000-000000000002', cid, 'Qualified',   20, 0.25),
    ('s0000001-0000-0000-0000-000000000003', cid, 'Proposal',    30, 0.50),
    ('s0000001-0000-0000-0000-000000000004', cid, 'Negotiation', 40, 0.75),
    ('s0000001-0000-0000-0000-000000000005', cid, 'Won',         50, 1.00),
    ('s0000001-0000-0000-0000-000000000006', cid, 'Lost',        60, 0.00)
  ON CONFLICT DO NOTHING;
END $$;
