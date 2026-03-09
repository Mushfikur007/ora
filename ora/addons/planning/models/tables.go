// Package models defines the database tables for the planning module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all planning-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS planning_roles (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			color       INT DEFAULT 0,
			sequence    INT DEFAULT 0,
			is_active   BOOL NOT NULL DEFAULT true,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS planning_slots (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING,
			company_id      STRING,
			employee_id     STRING,
			department_id   STRING,
			resource_id     STRING,
			resource_type   STRING DEFAULT 'user',
			user_id         STRING,
			manager_id      STRING,
			role_id         STRING,
			color           INT DEFAULT 0,
			start_datetime  TIMESTAMPTZ NOT NULL,
			end_datetime    TIMESTAMPTZ NOT NULL,
			allocated_hours DECIMAL(10,2) DEFAULT 0,
			allocated_percentage DECIMAL(10,2) DEFAULT 100,
			working_days_count DECIMAL(10,2) DEFAULT 0,
			state           STRING DEFAULT 'draft',
			is_published    BOOL DEFAULT false,
			publication_warning BOOL DEFAULT false,
			allow_self_unassign BOOL DEFAULT false,
			self_unassign_days_before INT DEFAULT 0,
			request_to_switch BOOL DEFAULT false,
			is_past         BOOL DEFAULT false,
			was_copied      BOOL DEFAULT false,
			template_autocomplete_ids JSONB DEFAULT '[]',
			template_id     STRING,
			previous_template_id STRING,
			recurrency_id   STRING,
			repeat          BOOL DEFAULT false,
			repeat_interval INT DEFAULT 1,
			repeat_type     STRING DEFAULT 'forever',
			repeat_until    TIMESTAMPTZ,
			note            TEXT,
			sale_line_id    STRING,
			project_id      STRING,
			task_id         STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS planning_recurrency (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			slot_id         STRING,
			company_id      STRING,
			repeat_interval INT DEFAULT 1,
			repeat_type     STRING DEFAULT 'forever',
			repeat_until    TIMESTAMPTZ,
			last_generated_end_datetime TIMESTAMPTZ,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS planning_slot_templates (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			role_id         STRING,
			start_time      DECIMAL(10,2) DEFAULT 8,
			duration        DECIMAL(10,2) DEFAULT 8,
			sequence        INT DEFAULT 0,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS planning_sends (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			note            TEXT,
			start_datetime  TIMESTAMPTZ,
			end_datetime    TIMESTAMPTZ,
			include_unassigned BOOL DEFAULT false,
			company_id      STRING,
			employee_ids    JSONB DEFAULT '[]',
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
