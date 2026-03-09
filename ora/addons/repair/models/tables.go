// Package models contains the database schema for the repair module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all repair-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS repair_orders (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			product_id      STRING NOT NULL,
			product_qty     DECIMAL(20,4) DEFAULT 1,
			product_uom     STRING,
			partner_id      STRING,
			company_id      STRING,
			user_id         STRING,
			state           STRING DEFAULT 'draft',
			schedule_date   TIMESTAMPTZ,
			lot_id          STRING,
			guarantee_limit TIMESTAMPTZ,
			pricelist_id    STRING,
			partner_invoice_id STRING,
			invoice_method  STRING DEFAULT 'none',
			invoice_id      STRING,
			location_id     STRING NOT NULL,
			location_dest_id STRING,
			picking_type_id STRING,
			move_id         STRING,
			internal_notes  TEXT,
			quotation_notes TEXT,
			description     TEXT,
			tag_ids         JSONB DEFAULT '[]',
			priority        STRING DEFAULT '0',
			amount_untaxed  DECIMAL(20,4) DEFAULT 0,
			amount_tax      DECIMAL(20,4) DEFAULT 0,
			amount_total    DECIMAL(20,4) DEFAULT 0,
			tracking        STRING DEFAULT 'none',
			sale_order_id   STRING,
			under_warranty  BOOL DEFAULT false,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS repair_order_lines (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			repair_id       STRING NOT NULL,
			company_id      STRING,
			name            TEXT NOT NULL,
			type            STRING DEFAULT 'add',
			product_id      STRING,
			product_uom_qty DECIMAL(20,4) DEFAULT 1,
			product_uom     STRING,
			price_unit      DECIMAL(20,4) DEFAULT 0,
			price_subtotal  DECIMAL(20,4) DEFAULT 0,
			price_total     DECIMAL(20,4) DEFAULT 0,
			tax_ids         JSONB DEFAULT '[]',
			location_id     STRING,
			location_dest_id STRING,
			lot_id          STRING,
			state           STRING DEFAULT 'draft',
			invoiced        BOOL DEFAULT false,
			invoice_line_id STRING,
			move_id         STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS repair_tags (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
