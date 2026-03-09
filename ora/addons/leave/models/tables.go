// Package models defines the database tables for the leave module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all leave-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS hr_leave_types (
			id                  STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name                STRING NOT NULL,
			code                STRING,
			company_id          STRING,
			sequence            INT DEFAULT 100,
			color               INT DEFAULT 0,
			icon_id             STRING,
			leave_validation_type STRING DEFAULT 'hr',
			requires_allocation STRING DEFAULT 'yes',
			allocation_type     STRING DEFAULT 'regular',
			allocation_validation_type STRING DEFAULT 'officer',
			validity_start      DATE,
			validity_stop       DATE,
			time_type           STRING DEFAULT 'leave',
			request_unit        STRING DEFAULT 'day',
			create_calendar_meeting BOOL DEFAULT true,
			responsible_ids     JSONB DEFAULT '[]',
			max_leaves          DECIMAL(10,2) DEFAULT 0,
			leaves_taken        DECIMAL(10,2) DEFAULT 0,
			remaining_leaves    DECIMAL(10,2) DEFAULT 0,
			virtual_remaining_leaves DECIMAL(10,2) DEFAULT 0,
			support_document    BOOL DEFAULT false,
			accruals_ids        JSONB DEFAULT '[]',
			overtime_deductible BOOL DEFAULT false,
			is_active           BOOL NOT NULL DEFAULT true,
			created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_leaves (
			id                  STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name                STRING,
			employee_id         STRING NOT NULL,
			employee_company_id STRING,
			department_id       STRING,
			manager_id          STRING,
			user_id             STRING,
			holiday_status_id   STRING NOT NULL,
			state               STRING NOT NULL DEFAULT 'draft',
			date_from           TIMESTAMPTZ NOT NULL,
			date_to             TIMESTAMPTZ NOT NULL,
			request_date_from   DATE,
			request_date_to     DATE,
			request_hour_from   STRING DEFAULT '8',
			request_hour_to     STRING DEFAULT '18',
			request_date_from_period STRING DEFAULT 'am',
			request_unit_half   BOOL DEFAULT false,
			request_unit_hours  BOOL DEFAULT false,
			number_of_days      DECIMAL(10,2) NOT NULL DEFAULT 0,
			number_of_hours     DECIMAL(10,2) DEFAULT 0,
			duration_display    STRING,
			meeting_id          STRING,
			parent_id           STRING,
			first_approver_id   STRING,
			second_approver_id  STRING,
			holiday_type        STRING DEFAULT 'employee',
			category_id         STRING,
			mode_company_id     STRING,
			multi_employee      BOOL DEFAULT false,
			notes               TEXT,
			supported_attachment_ids JSONB DEFAULT '[]',
			private_name        STRING,
			tz                  STRING,
			tz_mismatch         BOOL DEFAULT false,
			overtime_id         STRING,
			created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_leave_allocations (
			id                  STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name                STRING,
			name_validity       STRING,
			employee_id         STRING NOT NULL,
			department_id       STRING,
			manager_id          STRING,
			holiday_status_id   STRING NOT NULL,
			state               STRING NOT NULL DEFAULT 'draft',
			allocation_type     STRING DEFAULT 'regular',
			date_from           DATE DEFAULT CURRENT_DATE,
			date_to             DATE,
			number_of_days      DECIMAL(10,2) NOT NULL DEFAULT 0,
			max_leaves          DECIMAL(10,2) DEFAULT 0,
			leaves_taken        DECIMAL(10,2) DEFAULT 0,
			number_of_days_display DECIMAL(10,2) DEFAULT 0,
			approver_id         STRING,
			holiday_type        STRING DEFAULT 'employee',
			category_id         STRING,
			mode_company_id     STRING,
			multi_employee      BOOL DEFAULT false,
			accrual_plan_id     STRING,
			lastcall            DATE,
			nextcall            DATE,
			already_accrued     BOOL DEFAULT false,
			notes               TEXT,
			created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_leave_accrual_plans (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			transition_mode STRING DEFAULT 'immediately',
			carryover_date  STRING DEFAULT 'year_start',
			carryover_day   INT DEFAULT 1,
			carryover_month STRING DEFAULT 'jan',
			carryover_amount STRING DEFAULT 'none',
			carryover_max_amount DECIMAL(10,2) DEFAULT 0,
			added_value_type STRING DEFAULT 'day',
			is_based_on_worked_time BOOL DEFAULT false,
			level_ids       JSONB DEFAULT '[]',
			show_transition_mode BOOL DEFAULT false,
			is_active       BOOL NOT NULL DEFAULT true,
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
