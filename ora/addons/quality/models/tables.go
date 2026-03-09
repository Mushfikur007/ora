// Package models contains the database schema for the quality module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all quality-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS quality_points (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			company_id      STRING,
			product_ids     JSONB DEFAULT '[]',
			product_category_ids JSONB DEFAULT '[]',
			picking_type_ids JSONB DEFAULT '[]',
			test_type_id    STRING,
			test_type       STRING DEFAULT 'passfail',
			measure_on      STRING DEFAULT 'move_line',
			measure_frequency_type STRING DEFAULT 'all',
			measure_frequency_value DECIMAL(10,2) DEFAULT 0,
			measure_frequency_unit_value INT DEFAULT 0,
			measure_frequency_unit STRING,
			norm            DECIMAL(18,4) DEFAULT 0,
			tolerance_min   DECIMAL(18,4) DEFAULT 0,
			tolerance_max   DECIMAL(18,4) DEFAULT 0,
			norm_unit       STRING,
			note            TEXT,
			reason          TEXT,
			failure_message TEXT,
			operation_id    STRING,
			worksheet_template_id STRING,
			sequence        INT DEFAULT 1,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS quality_checks (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING,
			point_id        STRING,
			quality_state   STRING DEFAULT 'none',
			product_id      STRING,
			lot_id          STRING,
			company_id      STRING,
			team_id         STRING,
			user_id         STRING,
			control_date    TIMESTAMPTZ,
			picking_id      STRING,
			production_id   STRING,
			move_line_id    STRING,
			workorder_id    STRING,
			measure         DECIMAL(18,4) DEFAULT 0,
			norm            DECIMAL(18,4) DEFAULT 0,
			tolerance_min   DECIMAL(18,4) DEFAULT 0,
			tolerance_max   DECIMAL(18,4) DEFAULT 0,
			norm_unit       STRING,
			test_type_id    STRING,
			test_type       STRING DEFAULT 'passfail',
			picture         BYTEA,
			additional_note TEXT,
			note            TEXT,
			failure_message TEXT,
			warning_message TEXT,
			qty_line        DECIMAL(18,4) DEFAULT 0,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS quality_alert_stages (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			sequence    INT DEFAULT 1,
			fold        BOOL DEFAULT false,
			done        BOOL DEFAULT false,
			team_ids    JSONB DEFAULT '[]',
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS quality_alert_teams (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			company_id  STRING,
			alias_id    STRING,
			color       INT DEFAULT 0,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS quality_alerts (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL DEFAULT 'New',
			company_id      STRING,
			description     TEXT,
			product_tmpl_id STRING,
			product_id      STRING,
			lot_id          STRING,
			team_id         STRING,
			stage_id        STRING,
			user_id         STRING,
			partner_id      STRING,
			tag_ids         JSONB DEFAULT '[]',
			priority        STRING DEFAULT '0',
			date_assign     TIMESTAMPTZ,
			date_close      TIMESTAMPTZ,
			reason_id       STRING,
			action_corrective TEXT,
			action_preventive TEXT,
			picking_id      STRING,
			production_id   STRING,
			workcenter_id   STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
