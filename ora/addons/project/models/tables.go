// Package models defines the database tables for the project module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all project-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS project_projects (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			label_tasks     STRING DEFAULT 'Tasks',
			description     TEXT,
			partner_id      STRING,
			company_id      STRING,
			user_id         STRING,
			date_start      DATE,
			date            DATE,
			state           STRING DEFAULT 'open',
			last_update_status STRING,
			last_update_color INT DEFAULT 0,
			sequence        INT DEFAULT 10,
			color           INT DEFAULT 0,
			tag_ids         JSONB DEFAULT '[]',
			task_count      INT DEFAULT 0,
			privacy_visibility STRING DEFAULT 'portal',
			rating_status   STRING DEFAULT 'no',
			rating_status_period STRING DEFAULT 'monthly',
			is_favorite     BOOL DEFAULT false,
			allow_subtasks  BOOL DEFAULT true,
			allow_recurring_tasks BOOL DEFAULT false,
			allow_task_dependencies BOOL DEFAULT false,
			allow_milestones BOOL DEFAULT true,
			allow_timesheets BOOL DEFAULT false,
			analytic_account_id STRING,
			alias_name      STRING,
			alias_id        STRING,
			type_ids        JSONB DEFAULT '[]',
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS project_task_stages (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			description TEXT,
			sequence    INT DEFAULT 1,
			fold        BOOL DEFAULT false,
			is_closed   BOOL DEFAULT false,
			rating_template_id STRING,
			mail_template_id STRING,
			legend_blocked STRING DEFAULT 'Blocked',
			legend_done STRING DEFAULT 'Ready',
			legend_normal STRING DEFAULT 'In Progress',
			project_ids JSONB DEFAULT '[]',
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS project_tasks (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			description     TEXT,
			project_id      STRING,
			stage_id        STRING,
			user_ids        JSONB DEFAULT '[]',
			partner_id      STRING,
			company_id      STRING,
			parent_id       STRING,
			child_ids       JSONB DEFAULT '[]',
			depend_on_ids   JSONB DEFAULT '[]',
			state           STRING DEFAULT '01_in_progress',
			priority        STRING DEFAULT '0',
			kanban_state    STRING DEFAULT 'normal',
			sequence        INT DEFAULT 10,
			color           INT DEFAULT 0,
			date_assign     TIMESTAMPTZ,
			date_deadline   DATE,
			date_end        TIMESTAMPTZ,
			date_last_stage_update TIMESTAMPTZ DEFAULT now(),
			tag_ids         JSONB DEFAULT '[]',
			milestone_id    STRING,
			planned_hours   DECIMAL(10,2) DEFAULT 0,
			remaining_hours DECIMAL(10,2) DEFAULT 0,
			effective_hours DECIMAL(10,2) DEFAULT 0,
			total_hours_spent DECIMAL(10,2) DEFAULT 0,
			overtime        DECIMAL(10,2) DEFAULT 0,
			progress        DECIMAL(5,2) DEFAULT 0,
			working_days_close DECIMAL(10,2) DEFAULT 0,
			working_days_open DECIMAL(10,2) DEFAULT 0,
			working_hours_close DECIMAL(10,2) DEFAULT 0,
			working_hours_open DECIMAL(10,2) DEFAULT 0,
			recurring_task  BOOL DEFAULT false,
			recurrence_id   STRING,
			repeat_interval INT DEFAULT 1,
			repeat_unit     STRING DEFAULT 'week',
			repeat_type     STRING DEFAULT 'forever',
			repeat_until    DATE,
			repeat_number   INT DEFAULT 1,
			analytic_account_id STRING,
			displayed_image_id STRING,
			email_from      STRING,
			personal_stage_type_ids JSONB DEFAULT '[]',
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS project_milestones (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			project_id  STRING NOT NULL,
			sale_line_id STRING,
			deadline    DATE,
			is_reached  BOOL DEFAULT false,
			reached_date DATE,
			quantity_percentage DECIMAL(5,2) DEFAULT 0,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS project_updates (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			project_id  STRING NOT NULL,
			user_id     STRING,
			status      STRING DEFAULT 'on_track',
			progress    INT DEFAULT 0,
			date        DATE DEFAULT CURRENT_DATE,
			description TEXT,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS project_tags (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			color       INT DEFAULT 0,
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
