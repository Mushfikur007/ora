// Package models defines the database tables for the hr module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all hr-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS hr_departments (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			complete_name STRING,
			parent_id   STRING,
			parent_path STRING,
			company_id  STRING,
			manager_id  STRING,
			note        TEXT,
			color       INT DEFAULT 0,
			is_active   BOOL NOT NULL DEFAULT true,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_jobs (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			sequence        INT DEFAULT 10,
			department_id   STRING,
			company_id      STRING,
			description     TEXT,
			requirements    TEXT,
			no_of_recruitment INT DEFAULT 0,
			no_of_hired_employee INT DEFAULT 0,
			expected_employees INT DEFAULT 0,
			state           STRING DEFAULT 'recruit',
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_work_locations (
			id            STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name          STRING NOT NULL,
			company_id    STRING,
			address_id    STRING,
			location_type STRING DEFAULT 'home',
			is_active     BOOL NOT NULL DEFAULT true,
			created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_employees (
			id                  STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name                STRING NOT NULL,
			user_id             STRING,
			company_id          STRING,
			department_id       STRING,
			job_id              STRING,
			job_title           STRING,
			parent_id           STRING,
			coach_id            STRING,
			address_id          STRING,
			work_location_id    STRING,
			work_phone          STRING,
			work_email          STRING,
			mobile_phone        STRING,
			work_contact_id     STRING,
			resource_id         STRING,
			resource_calendar_id STRING,
			employee_type       STRING DEFAULT 'employee',
			marital             STRING DEFAULT 'single',
			gender              STRING,
			birthday            DATE,
			place_of_birth      STRING,
			country_of_birth    STRING,
			country_id          STRING,
			identification_id   STRING,
			passport_id         STRING,
			ssnid               STRING,
			sinid               STRING,
			permit_no           STRING,
			visa_no             STRING,
			visa_expire         DATE,
			work_permit_expiration_date DATE,
			work_permit_scheduled_activity BOOL DEFAULT false,
			study_field         STRING,
			study_school        STRING,
			certificate         STRING DEFAULT 'other',
			emergency_contact   STRING,
			emergency_phone     STRING,
			km_home_work        INT DEFAULT 0,
			private_email       STRING,
			private_phone       STRING,
			private_street      STRING,
			private_street2     STRING,
			private_city        STRING,
			private_state_id    STRING,
			private_zip         STRING,
			private_country_id  STRING,
			bank_account_id     STRING,
			image_url           STRING,
			color               INT DEFAULT 0,
			pin                 STRING,
			barcode             STRING,
			departure_reason_id STRING,
			departure_description TEXT,
			departure_date      DATE,
			vehicle             STRING,
			contract_id         STRING,
			children            INT DEFAULT 0,
			registration_number STRING,
			additional_note     TEXT,
			notes               TEXT,
			lang                STRING DEFAULT 'en_US',
			is_active           BOOL NOT NULL DEFAULT true,
			created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_contracts (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			employee_id     STRING NOT NULL,
			department_id   STRING,
			job_id          STRING,
			company_id      STRING,
			state           STRING NOT NULL DEFAULT 'draft',
			kanban_state    STRING DEFAULT 'normal',
			date_start      DATE NOT NULL DEFAULT CURRENT_DATE,
			date_end        DATE,
			trial_date_end  DATE,
			structure_type_id STRING,
			resource_calendar_id STRING,
			wage            DECIMAL(18,2) NOT NULL DEFAULT 0,
			wage_type       STRING DEFAULT 'monthly',
			contract_type_id STRING,
			hr_responsible_id STRING,
			notes           TEXT,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_skill_types (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			color       INT DEFAULT 0,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_skills (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			skill_type_id STRING NOT NULL,
			color       INT DEFAULT 0,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_skill_levels (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			skill_type_id   STRING NOT NULL,
			level_progress  INT DEFAULT 0,
			default_level   BOOL DEFAULT false,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_employee_skills (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			employee_id     STRING NOT NULL,
			skill_id        STRING NOT NULL,
			skill_level_id  STRING,
			skill_type_id   STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_plans (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			company_id  STRING,
			plan_type   STRING DEFAULT 'other',
			department_id STRING,
			steps       JSONB DEFAULT '[]',
			is_active   BOOL NOT NULL DEFAULT true,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_departure_reasons (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			sequence    INT DEFAULT 10,
			reason_code INT,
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
