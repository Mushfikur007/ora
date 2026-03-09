// Package models contains the database schema for the maintenance module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all maintenance-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS maintenance_equipment_categories (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			company_id      STRING,
			technician_user_id STRING,
			color           INT DEFAULT 0,
			note            TEXT,
			fold            BOOL DEFAULT false,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS maintenance_equipment (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			company_id      STRING,
			category_id     STRING,
			technician_user_id STRING,
			owner_user_id   STRING,
			employee_id     STRING,
			department_id   STRING,
			location        STRING,
			model           STRING,
			serial_no       STRING,
			assign_date     DATE,
			effective_date  DATE,
			cost            DECIMAL(18,2) DEFAULT 0,
			note            TEXT,
			scrap_date      DATE,
			warranty_date   DATE,
			color           INT DEFAULT 0,
			partner_id      STRING,
			partner_ref     STRING,
			period          INT DEFAULT 0,
			maintenance_duration DECIMAL(10,2) DEFAULT 0,
			next_action_date DATE,
			maintenance_open_count INT DEFAULT 0,
			expected_mtbf   INT DEFAULT 0,
			mtbf            INT DEFAULT 0,
			mttr            INT DEFAULT 0,
			estimated_next_failure DATE,
			latest_failure_date DATE,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS maintenance_stages (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			sequence    INT DEFAULT 1,
			done        BOOL DEFAULT false,
			fold        BOOL DEFAULT false,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS maintenance_requests (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			company_id      STRING,
			description     TEXT,
			request_date    DATE DEFAULT CURRENT_DATE,
			close_date      DATE,
			schedule_date   DATE,
			maintenance_type STRING DEFAULT 'corrective',
			stage_id        STRING,
			equipment_id    STRING,
			category_id     STRING,
			employee_id     STRING,
			department_id   STRING,
			user_id         STRING,
			owner_user_id   STRING,
			manager_id      STRING,
			technician_user_id STRING,
			priority        STRING DEFAULT '0',
			kanban_state    STRING DEFAULT 'normal',
			color           INT DEFAULT 0,
			duration        DECIMAL(10,2) DEFAULT 0,
			note            TEXT,
			archive         BOOL DEFAULT false,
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
