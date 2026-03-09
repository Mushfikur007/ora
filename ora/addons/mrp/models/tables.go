// Package models contains the database schema for the mrp module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all mrp-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS mrp_boms (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			code            STRING,
			product_tmpl_id STRING NOT NULL,
			product_id      STRING,
			product_qty     DECIMAL(18,4) NOT NULL DEFAULT 1,
			product_uom_id  STRING,
			bom_type        STRING NOT NULL DEFAULT 'normal',
			company_id      STRING,
			sequence        INT DEFAULT 0,
			ready_to_produce STRING DEFAULT 'asap',
			picking_type_id STRING,
			consumption     STRING DEFAULT 'warning',
			allow_operation_dependencies BOOL DEFAULT false,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS mrp_bom_lines (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			bom_id          STRING NOT NULL,
			product_id      STRING NOT NULL,
			product_qty     DECIMAL(18,4) NOT NULL DEFAULT 1,
			product_uom_id  STRING,
			sequence        INT DEFAULT 1,
			company_id      STRING,
			operation_id    STRING,
			manual_consumption BOOL DEFAULT false,
			cost_share      DECIMAL(5,2) DEFAULT 0,
			possible_bom_product_template_attribute_value_ids JSONB DEFAULT '[]',
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS mrp_productions (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL DEFAULT 'New',
			origin          STRING,
			product_id      STRING NOT NULL,
			product_tmpl_id STRING,
			product_qty     DECIMAL(18,4) NOT NULL DEFAULT 1,
			product_uom_id  STRING,
			qty_produced    DECIMAL(18,4) DEFAULT 0,
			qty_producing   DECIMAL(18,4) DEFAULT 0,
			bom_id          STRING,
			routing_id      STRING,
			state           STRING NOT NULL DEFAULT 'draft',
			priority        STRING DEFAULT '0',
			date_start      TIMESTAMPTZ,
			date_finished   TIMESTAMPTZ,
			date_deadline   TIMESTAMPTZ,
			date_planned_start TIMESTAMPTZ DEFAULT now(),
			date_planned_finished TIMESTAMPTZ,
			duration_expected DECIMAL(18,2) DEFAULT 0,
			duration         DECIMAL(18,2) DEFAULT 0,
			location_src_id STRING,
			location_dest_id STRING,
			picking_type_id STRING,
			lot_producing_id STRING,
			company_id      STRING,
			user_id         STRING,
			propagate_cancel BOOL DEFAULT false,
			is_locked       BOOL DEFAULT true,
			consumption     STRING DEFAULT 'warning',
			reservation_state STRING DEFAULT 'confirmed',
			components_availability STRING,
			components_availability_state STRING DEFAULT 'available',
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS mrp_workcenters (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			code            STRING,
			working_state   STRING DEFAULT 'normal',
			resource_id     STRING,
			company_id      STRING,
			note            TEXT,
			capacity        DECIMAL(10,2) NOT NULL DEFAULT 1,
			sequence        INT DEFAULT 1,
			color           INT DEFAULT 0,
			costs_hour      DECIMAL(10,2) DEFAULT 0,
			time_start      DECIMAL(10,2) DEFAULT 0,
			time_stop       DECIMAL(10,2) DEFAULT 0,
			time_efficiency DECIMAL(5,2) DEFAULT 100,
			oee_target      DECIMAL(5,2) DEFAULT 90,
			alternative_workcenter_ids JSONB DEFAULT '[]',
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS mrp_workorders (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			production_id   STRING NOT NULL,
			workcenter_id   STRING NOT NULL,
			product_id      STRING,
			operation_id    STRING,
			state           STRING NOT NULL DEFAULT 'pending',
			qty_produced    DECIMAL(18,4) DEFAULT 0,
			qty_producing   DECIMAL(18,4) DEFAULT 0,
			qty_production  DECIMAL(18,4) DEFAULT 0,
			qty_remaining   DECIMAL(18,4) DEFAULT 0,
			capacity        DECIMAL(10,2) DEFAULT 1,
			duration         DECIMAL(18,2) DEFAULT 0,
			duration_expected DECIMAL(18,2) DEFAULT 0,
			duration_unit   DECIMAL(18,2) DEFAULT 0,
			duration_percent INT DEFAULT 100,
			date_start      TIMESTAMPTZ,
			date_finished   TIMESTAMPTZ,
			date_planned_start TIMESTAMPTZ,
			date_planned_finished TIMESTAMPTZ,
			leave_id        STRING,
			is_user_working BOOL DEFAULT false,
			working_date    TIMESTAMPTZ,
			costs_hour      DECIMAL(10,2) DEFAULT 0,
			company_id      STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS mrp_routings (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			workcenter_id   STRING NOT NULL,
			bom_id          STRING,
			company_id      STRING,
			sequence        INT DEFAULT 0,
			time_mode       STRING DEFAULT 'auto',
			time_mode_batch INT DEFAULT 10,
			time_cycle      DECIMAL(18,2) DEFAULT 0,
			time_cycle_manual DECIMAL(18,2) DEFAULT 0,
			note            TEXT,
			worksheet_type  STRING DEFAULT 'pdf',
			worksheet       BYTEA,
			worksheet_url   STRING,
			worksheet_google_slide STRING,
			quality_point_ids JSONB DEFAULT '[]',
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS mrp_unbuild (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL DEFAULT 'New',
			product_id      STRING NOT NULL,
			product_qty     DECIMAL(18,4) NOT NULL DEFAULT 1,
			product_uom_id  STRING,
			bom_id          STRING,
			mo_id           STRING,
			lot_id          STRING,
			company_id      STRING,
			location_id     STRING,
			location_dest_id STRING,
			state           STRING NOT NULL DEFAULT 'draft',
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
