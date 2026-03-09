// Package models defines the database tables for the payroll module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all payroll-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS payroll_structure_types (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			country_id      STRING,
			wage_type       STRING NOT NULL DEFAULT 'monthly',
			default_struct_id STRING,
			default_resource_calendar_id STRING,
			default_work_entry_type_id STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS payroll_structures (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			code            STRING,
			type_id         STRING,
			country_id      STRING,
			note            TEXT,
			use_worked_day_lines BOOL DEFAULT true,
			schedule_pay    STRING DEFAULT 'monthly',
			unpaid_work_entry_type_ids JSONB DEFAULT '[]',
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS payroll_rule_categories (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			code        STRING,
			parent_id   STRING,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS payroll_salary_rules (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			code            STRING NOT NULL,
			category_id     STRING,
			struct_id       STRING,
			sequence        INT DEFAULT 5,
			quantity        STRING DEFAULT '1.0',
			amount_select   STRING NOT NULL DEFAULT 'fix',
			amount_fix      DECIMAL(18,2) DEFAULT 0,
			amount_percentage DECIMAL(10,4) DEFAULT 0,
			amount_percentage_base STRING,
			amount_python_compute TEXT,
			condition_select STRING DEFAULT 'none',
			condition_range STRING,
			condition_range_min DECIMAL(18,2),
			condition_range_max DECIMAL(18,2),
			condition_python TEXT,
			partner_id      STRING,
			appears_on_payslip BOOL DEFAULT true,
			appears_on_employee_cost_dashboard BOOL DEFAULT false,
			note            TEXT,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS payroll_payslips (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL DEFAULT 'New',
			number          STRING,
			employee_id     STRING NOT NULL,
			department_id   STRING,
			company_id      STRING,
			struct_id       STRING,
			contract_id     STRING,
			state           STRING NOT NULL DEFAULT 'draft',
			date_from       DATE NOT NULL,
			date_to         DATE NOT NULL,
			date            DATE DEFAULT CURRENT_DATE,
			paid_date       DATE,
			basic_wage      DECIMAL(18,2) DEFAULT 0,
			gross_wage      DECIMAL(18,2) DEFAULT 0,
			net_wage        DECIMAL(18,2) DEFAULT 0,
			total_tax       DECIMAL(18,2) DEFAULT 0,
			total_deduction DECIMAL(18,2) DEFAULT 0,
			currency        STRING DEFAULT 'USD',
			payslip_run_id  STRING,
			journal_id      STRING,
			move_id         STRING,
			credit_note     BOOL DEFAULT false,
			has_negative_net_to_report BOOL DEFAULT false,
			is_regular      BOOL DEFAULT true,
			is_supercontribution BOOL DEFAULT false,
			note            TEXT,
			warning_message TEXT,
			edited          BOOL DEFAULT false,
			queued_for_pdf  BOOL DEFAULT false,
			line_ids        JSONB DEFAULT '[]',
			worked_days_line_ids JSONB DEFAULT '[]',
			input_line_ids  JSONB DEFAULT '[]',
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS payroll_payslip_runs (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			company_id      STRING,
			state           STRING NOT NULL DEFAULT 'draft',
			date_start      DATE NOT NULL,
			date_end        DATE NOT NULL,
			credit_note     BOOL DEFAULT false,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS payroll_contributions (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			partner_id      STRING,
			company_id      STRING,
			contribution_type STRING DEFAULT 'other',
			description     TEXT,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS payroll_work_entry_types (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			code            STRING NOT NULL,
			color           INT DEFAULT 0,
			sequence        INT DEFAULT 25,
			round_days      STRING DEFAULT 'NO',
			round_days_type STRING DEFAULT 'HALF-UP',
			is_leave        BOOL DEFAULT false,
			is_unforeseen   BOOL DEFAULT false,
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
