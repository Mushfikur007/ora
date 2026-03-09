// Package models defines the database tables for the recruitment module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all recruitment-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS hr_recruitment_stages (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			sequence    INT DEFAULT 10,
			fold        BOOL DEFAULT false,
			hired_stage BOOL DEFAULT false,
			legend_blocked STRING DEFAULT 'Blocked',
			legend_done STRING DEFAULT 'Ready for next stage',
			legend_normal STRING DEFAULT 'In Progress',
			template_id STRING,
			is_active   BOOL NOT NULL DEFAULT true,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_applicant_categories (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			color       INT DEFAULT 0,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_applicants (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			partner_name    STRING NOT NULL,
			email_from      STRING,
			partner_phone   STRING,
			partner_mobile  STRING,
			partner_id      STRING,
			stage_id        STRING,
			last_stage_id   STRING,
			company_id      STRING,
			user_id         STRING,
			job_id          STRING,
			department_id   STRING,
			type_id         STRING,
			priority        STRING DEFAULT '0',
			kanban_state    STRING DEFAULT 'normal',
			date_closed     TIMESTAMPTZ,
			date_open       TIMESTAMPTZ,
			date_last_stage_update TIMESTAMPTZ DEFAULT now(),
			source_id       STRING,
			medium_id       STRING,
			campaign_id     STRING,
			refuse_reason_id STRING,
			categ_ids       JSONB DEFAULT '[]',
			availability    DATE,
			salary_proposed DECIMAL(18,2) DEFAULT 0,
			salary_proposed_extra STRING,
			salary_expected DECIMAL(18,2) DEFAULT 0,
			salary_expected_extra STRING,
			employee_id     STRING,
			employee_name   STRING,
			emp_id          STRING,
			applicant_notes TEXT,
			description     TEXT,
			delay_close     DECIMAL(10,2) DEFAULT 0,
			color           INT DEFAULT 0,
			probability     DECIMAL(5,2) DEFAULT 0,
			linkedin_profile STRING,
			interviewer_ids JSONB DEFAULT '[]',
			meeting_ids     JSONB DEFAULT '[]',
			refuse_date     DATE,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_recruitment_sources (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			source_id   STRING,
			medium_id   STRING,
			job_id      STRING,
			alias_id    STRING,
			url         STRING,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_recruitment_degrees (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			sequence    INT DEFAULT 1,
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
