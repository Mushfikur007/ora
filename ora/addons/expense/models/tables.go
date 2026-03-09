// Package models defines the database tables for the expense module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all expense-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS hr_expenses (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			employee_id     STRING NOT NULL,
			product_id      STRING,
			company_id      STRING,
			date            DATE NOT NULL DEFAULT CURRENT_DATE,
			accounting_date DATE,
			unit_amount     DECIMAL(18,2) NOT NULL DEFAULT 0,
			quantity        DECIMAL(18,4) NOT NULL DEFAULT 1,
			tax_ids         JSONB DEFAULT '[]',
			total_amount    DECIMAL(18,2) NOT NULL DEFAULT 0,
			untaxed_amount  DECIMAL(18,2) DEFAULT 0,
			amount_tax      DECIMAL(18,2) DEFAULT 0,
			total_amount_company DECIMAL(18,2) DEFAULT 0,
			currency        STRING DEFAULT 'USD',
			company_currency STRING,
			product_uom_id  STRING,
			analytic_distribution JSONB,
			account_id      STRING,
			sheet_id        STRING,
			payment_mode    STRING DEFAULT 'own_account',
			state           STRING NOT NULL DEFAULT 'draft',
			description     TEXT,
			reference       STRING,
			is_refused      BOOL DEFAULT false,
			sample          BOOL DEFAULT false,
			nb_attachment   INT DEFAULT 0,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_expense_sheets (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			employee_id     STRING NOT NULL,
			company_id      STRING,
			user_id         STRING,
			manager_id      STRING,
			state           STRING NOT NULL DEFAULT 'draft',
			approval_state  STRING DEFAULT 'submit',
			payment_state   STRING DEFAULT 'not_paid',
			approval_date   TIMESTAMPTZ,
			accounting_date DATE,
			total_amount    DECIMAL(18,2) NOT NULL DEFAULT 0,
			untaxed_amount  DECIMAL(18,2) DEFAULT 0,
			total_amount_taxes DECIMAL(18,2) DEFAULT 0,
			amount_residual DECIMAL(18,2) DEFAULT 0,
			currency        STRING DEFAULT 'USD',
			journal_id      STRING,
			bank_journal_id STRING,
			account_move_ids JSONB DEFAULT '[]',
			department_id   STRING,
			payment_mode    STRING DEFAULT 'own_account',
			employee_journal_id STRING,
			nb_expense      INT DEFAULT 0,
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
