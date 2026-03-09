// Package models defines the database tables for the sale module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all sale-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS sale_orders (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL DEFAULT 'New',
			origin          STRING,
			client_order_ref STRING,
			state           STRING NOT NULL DEFAULT 'draft',
			date_order      TIMESTAMPTZ NOT NULL DEFAULT now(),
			validity_date   DATE,
			commitment_date TIMESTAMPTZ,
			expected_date   TIMESTAMPTZ,
			partner_id      STRING NOT NULL,
			partner_invoice_id STRING,
			partner_shipping_id STRING,
			pricelist_id    STRING,
			currency        STRING NOT NULL DEFAULT 'USD',
			company_id      STRING,
			user_id         STRING,
			team_id         STRING,
			warehouse_id    STRING,
			fiscal_position_id STRING,
			payment_term_id STRING,
			analytic_account_id STRING,
			campaign_id     STRING,
			medium_id       STRING,
			source_id       STRING,
			amount_untaxed  DECIMAL(18,2) NOT NULL DEFAULT 0,
			amount_tax      DECIMAL(18,2) NOT NULL DEFAULT 0,
			amount_total    DECIMAL(18,2) NOT NULL DEFAULT 0,
			amount_to_invoice DECIMAL(18,2) DEFAULT 0,
			amount_invoiced DECIMAL(18,2) DEFAULT 0,
			note            TEXT,
			require_signature BOOL DEFAULT true,
			require_payment BOOL DEFAULT false,
			signed_by       STRING,
			signed_on       TIMESTAMPTZ,
			invoice_status  STRING DEFAULT 'no',
			delivery_status STRING,
			locked          BOOL DEFAULT false,
			prepayment_percent DECIMAL(5,2) DEFAULT 0,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS sale_order_lines (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			order_id        STRING NOT NULL,
			sequence        INT DEFAULT 10,
			name            TEXT NOT NULL,
			product_id      STRING,
			product_uom_id  STRING,
			product_uom_qty DECIMAL(18,4) NOT NULL DEFAULT 1,
			product_uom_category STRING,
			qty_delivered    DECIMAL(18,4) DEFAULT 0,
			qty_delivered_method STRING DEFAULT 'manual',
			qty_invoiced    DECIMAL(18,4) DEFAULT 0,
			qty_to_invoice  DECIMAL(18,4) DEFAULT 0,
			price_unit      DECIMAL(18,4) NOT NULL DEFAULT 0,
			price_subtotal  DECIMAL(18,2) NOT NULL DEFAULT 0,
			price_tax       DECIMAL(18,2) NOT NULL DEFAULT 0,
			price_total     DECIMAL(18,2) NOT NULL DEFAULT 0,
			price_reduce    DECIMAL(18,4) DEFAULT 0,
			price_reduce_taxinc DECIMAL(18,4) DEFAULT 0,
			discount        DECIMAL(5,2) NOT NULL DEFAULT 0,
			tax_ids         JSONB DEFAULT '[]',
			analytic_distribution JSONB,
			customer_lead   DECIMAL(10,2) DEFAULT 0,
			display_type    STRING,
			invoice_status  STRING DEFAULT 'no',
			is_downpayment  BOOL DEFAULT false,
			state           STRING DEFAULT 'draft',
			currency        STRING DEFAULT 'USD',
			company_id      STRING,
			salesman_id     STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS sale_order_templates (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			note            TEXT,
			number_of_days  INT DEFAULT 0,
			require_signature BOOL DEFAULT true,
			require_payment BOOL DEFAULT false,
			prepayment_percent DECIMAL(5,2) DEFAULT 1,
			mail_template_id STRING,
			journal_id      STRING,
			company_id      STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS sale_order_template_lines (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			template_id     STRING NOT NULL,
			name            TEXT NOT NULL,
			product_id      STRING,
			product_uom_qty DECIMAL(18,4) DEFAULT 1,
			product_uom_id  STRING,
			display_type    STRING,
			sequence        INT DEFAULT 10,
			company_id      STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
