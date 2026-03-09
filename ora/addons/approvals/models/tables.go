// Package models contains the database schema for the approvals module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all approvals-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS approval_categories (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			company_id      STRING,
			sequence        INT DEFAULT 10,
			description     TEXT,
			image           BYTEA,
			approval_type   STRING DEFAULT 'required',
			approval_minimum INT DEFAULT 1,
			automated_sequence BOOL DEFAULT false,
			sequence_code   STRING,
			manager_approval STRING DEFAULT 'approver',
			exclusive_user  BOOL DEFAULT false,
			has_date        STRING DEFAULT 'no',
			has_period      STRING DEFAULT 'no',
			has_quantity     STRING DEFAULT 'no',
			has_amount      STRING DEFAULT 'no',
			has_reference    STRING DEFAULT 'no',
			has_partner      STRING DEFAULT 'no',
			has_payment_method STRING DEFAULT 'no',
			has_location     STRING DEFAULT 'no',
			has_product      STRING DEFAULT 'no',
			requirer_document STRING DEFAULT 'no',
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS approval_requests (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			category_id     STRING NOT NULL,
			company_id      STRING,
			request_owner_id STRING NOT NULL,
			request_status  STRING DEFAULT 'new',
			date            TIMESTAMPTZ DEFAULT now(),
			date_start      TIMESTAMPTZ,
			date_end        TIMESTAMPTZ,
			date_confirmed  TIMESTAMPTZ,
			quantity        DECIMAL(20,4) DEFAULT 0,
			amount          DECIMAL(20,4) DEFAULT 0,
			currency_id     STRING,
			reference       STRING,
			partner_id      STRING,
			payment_method  STRING,
			location        STRING,
			reason          TEXT,
			approver_ids    JSONB DEFAULT '[]',
			product_line_ids JSONB DEFAULT '[]',
			attachment_number INT DEFAULT 0,
			has_access_to_request BOOL DEFAULT true,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS approval_approvers (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			request_id      STRING NOT NULL,
			user_id         STRING NOT NULL,
			status          STRING DEFAULT 'new',
			can_edit        BOOL DEFAULT false,
			existing_request_user_ids JSONB DEFAULT '[]',
			category_approver STRING DEFAULT 'required',
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS approval_product_lines (
			id                  STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			approval_request_id STRING NOT NULL,
			product_id          STRING,
			description         TEXT,
			quantity            DECIMAL(20,4) DEFAULT 1,
			product_uom_id      STRING,
			company_id          STRING,
			created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
