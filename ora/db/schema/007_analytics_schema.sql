-- =============================================================
-- ORA ERP – Phase 5: Search & Analytics Schema
-- =============================================================

-- Analytics sales events (JSONB for flexible data)
CREATE TABLE IF NOT EXISTS analytics_sales (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  data JSONB NOT NULL DEFAULT '{}',
  timestamp TIMESTAMPTZ NOT NULL DEFAULT now(),
  INDEX idx_analytics_sales_company (company_id),
  INDEX idx_analytics_sales_ts (timestamp DESC)
);

-- Analytics finance events
CREATE TABLE IF NOT EXISTS analytics_finance (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  data JSONB NOT NULL DEFAULT '{}',
  timestamp TIMESTAMPTZ NOT NULL DEFAULT now(),
  INDEX idx_analytics_finance_company (company_id),
  INDEX idx_analytics_finance_ts (timestamp DESC)
);

-- AI/ML predictions store
CREATE TABLE IF NOT EXISTS predictions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  type TEXT NOT NULL,          -- 'sales_forecast', 'inventory_demand', 'anomaly', etc.
  payload JSONB NOT NULL DEFAULT '{}',
  confidence NUMERIC(5,4),     -- 0.0000 – 1.0000
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ,      -- when this prediction is stale
  INDEX idx_predictions_company (company_id),
  INDEX idx_predictions_type (type),
  INDEX idx_predictions_created (created_at DESC)
);

-- Search index metadata (tracks what's been indexed in OpenSearch)
CREATE TABLE IF NOT EXISTS search_index_meta (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  entity_type TEXT NOT NULL,   -- 'invoice', 'product', 'employee', etc.
  entity_id UUID NOT NULL,
  company_id UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  indexed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  version INT NOT NULL DEFAULT 1,
  UNIQUE (entity_type, entity_id)
);
