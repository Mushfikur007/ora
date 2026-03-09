// Package models defines the database tables for the crm module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all crm-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS crm_stages (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			sequence    INT DEFAULT 1,
			is_won      BOOL DEFAULT false,
			fold        BOOL DEFAULT false,
			requirements TEXT,
			team_id     STRING,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS crm_teams (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			sequence        INT DEFAULT 10,
			company_id      STRING,
			user_id         STRING,
			member_ids      JSONB DEFAULT '[]',
			color           INT DEFAULT 0,
			use_leads       BOOL DEFAULT true,
			use_opportunities BOOL DEFAULT true,
			use_quotations  BOOL DEFAULT true,
			use_invoices    BOOL DEFAULT true,
			alias_id        STRING,
			assignment_enabled BOOL DEFAULT false,
			assignment_auto_enabled BOOL DEFAULT false,
			assignment_domain STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS crm_leads (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			partner_id      STRING,
			partner_name    STRING,
			contact_name    STRING,
			function        STRING,
			title           STRING,
			email_from      STRING,
			phone           STRING,
			mobile          STRING,
			website         STRING,
			street          STRING,
			street2         STRING,
			city            STRING,
			state_id        STRING,
			zip             STRING,
			country_id      STRING,
			lang_id         STRING,
			company_id      STRING,
			user_id         STRING,
			team_id         STRING,
			stage_id        STRING,
			type            STRING NOT NULL DEFAULT 'lead',
			priority        STRING DEFAULT '0',
			kanban_state    STRING DEFAULT 'grey',
			color           INT DEFAULT 0,
			tag_ids         JSONB DEFAULT '[]',
			description     TEXT,
			referred        STRING,
			source_id       STRING,
			medium_id       STRING,
			campaign_id     STRING,
			probability     DECIMAL(5,2) DEFAULT 0,
			automated_probability DECIMAL(5,2) DEFAULT 0,
			expected_revenue DECIMAL(18,2) DEFAULT 0,
			prorated_revenue DECIMAL(18,2) DEFAULT 0,
			recurring_revenue DECIMAL(18,2) DEFAULT 0,
			recurring_revenue_monthly DECIMAL(18,2) DEFAULT 0,
			recurring_plan  STRING,
			date_open       TIMESTAMPTZ,
			date_closed     TIMESTAMPTZ,
			date_action_last TIMESTAMPTZ,
			date_deadline   DATE,
			date_last_stage_update TIMESTAMPTZ DEFAULT now(),
			date_conversion TIMESTAMPTZ,
			day_open        DECIMAL(10,2) DEFAULT 0,
			day_close       DECIMAL(10,2) DEFAULT 0,
			lost_reason_id  STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			active          BOOL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS crm_lost_reasons (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			is_active   BOOL NOT NULL DEFAULT true,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS crm_tags (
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
