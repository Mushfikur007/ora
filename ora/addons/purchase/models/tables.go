// Package models defines the database tables for the purchase module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all purchase-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS purchase_orders (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL DEFAULT 'New',
			origin          STRING,
			partner_ref     STRING,
			state           STRING NOT NULL DEFAULT 'draft',
			priority        STRING DEFAULT '0',
			date_order      TIMESTAMPTZ NOT NULL DEFAULT now(),
			date_approve    TIMESTAMPTZ,
			date_planned    TIMESTAMPTZ,
			date_calendar_start TIMESTAMPTZ,
			partner_id      STRING NOT NULL,
			dest_address_id STRING,
			currency        STRING NOT NULL DEFAULT 'USD',
			company_id      STRING,
			user_id         STRING,
			fiscal_position_id STRING,
			payment_term_id STRING,
			incoterm_id     STRING,
			picking_type_id STRING,
			group_id        STRING,
			amount_untaxed  DECIMAL(18,2) NOT NULL DEFAULT 0,
			amount_tax      DECIMAL(18,2) NOT NULL DEFAULT 0,
			amount_total    DECIMAL(18,2) NOT NULL DEFAULT 0,
			invoice_status  STRING DEFAULT 'no',
			receipt_status  STRING,
			notes           TEXT,
			receipt_reminder_email BOOL DEFAULT false,
			reminder_date_before_receipt INT DEFAULT 1,
			mail_reception_confirmed BOOL DEFAULT false,
			mail_remind_today BOOL DEFAULT false,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS purchase_order_lines (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			order_id        STRING NOT NULL,
			sequence        INT DEFAULT 10,
			name            TEXT NOT NULL,
			product_id      STRING,
			product_uom_id  STRING,
			product_qty     DECIMAL(18,4) NOT NULL DEFAULT 1,
			product_uom_category STRING,
			qty_received    DECIMAL(18,4) DEFAULT 0,
			qty_received_method STRING DEFAULT 'manual',
			qty_invoiced    DECIMAL(18,4) DEFAULT 0,
			qty_to_invoice  DECIMAL(18,4) DEFAULT 0,
			price_unit      DECIMAL(18,4) NOT NULL DEFAULT 0,
			price_subtotal  DECIMAL(18,2) NOT NULL DEFAULT 0,
			price_tax       DECIMAL(18,2) NOT NULL DEFAULT 0,
			price_total     DECIMAL(18,2) NOT NULL DEFAULT 0,
			discount        DECIMAL(5,2) DEFAULT 0,
			tax_ids         JSONB DEFAULT '[]',
			analytic_distribution JSONB,
			date_planned    TIMESTAMPTZ,
			date_order      TIMESTAMPTZ,
			display_type    STRING,
			product_packaging_id STRING,
			product_packaging_qty DECIMAL(18,4),
			propagate_cancel BOOL DEFAULT false,
			state           STRING DEFAULT 'draft',
			currency        STRING DEFAULT 'USD',
			company_id      STRING,
			partner_id      STRING,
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
