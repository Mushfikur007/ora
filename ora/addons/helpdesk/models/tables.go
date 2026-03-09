// Package models contains the database schema for the helpdesk module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all helpdesk-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS helpdesk_teams (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			company_id      STRING,
			sequence        INT DEFAULT 10,
			color           INT DEFAULT 0,
			description     TEXT,
			use_sla         BOOL DEFAULT false,
			use_rating      BOOL DEFAULT false,
			use_website_helpdesk_form BOOL DEFAULT false,
			use_credit_notes BOOL DEFAULT false,
			use_coupons     BOOL DEFAULT false,
			use_product_returns BOOL DEFAULT false,
			use_product_repairs BOOL DEFAULT false,
			use_twitter     BOOL DEFAULT false,
			auto_close_ticket BOOL DEFAULT false,
			auto_close_day  INT DEFAULT 7,
			assign_method   STRING DEFAULT 'manual',
			member_ids      JSONB DEFAULT '[]',
			privacy_visibility STRING DEFAULT 'invited_internal',
			alias_id        STRING,
			resource_calendar_id STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS helpdesk_stages (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			sequence    INT DEFAULT 10,
			is_close    BOOL DEFAULT false,
			fold        BOOL DEFAULT false,
			team_ids    JSONB DEFAULT '[]',
			template_id STRING,
			legend_blocked STRING DEFAULT 'Blocked',
			legend_done STRING DEFAULT 'Done',
			legend_normal STRING DEFAULT 'In Progress',
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS helpdesk_ticket_types (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS helpdesk_tickets (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			team_id         STRING,
			user_id         STRING,
			partner_id      STRING,
			partner_name    STRING,
			partner_email   STRING,
			partner_phone   STRING,
			company_id      STRING,
			stage_id        STRING,
			ticket_type_id  STRING,
			ticket_ref      STRING,
			priority        STRING DEFAULT '0',
			kanban_state    STRING DEFAULT 'normal',
			tag_ids         JSONB DEFAULT '[]',
			description     TEXT,
			date_last_stage_update TIMESTAMPTZ DEFAULT now(),
			assign_date     TIMESTAMPTZ,
			close_date      TIMESTAMPTZ,
			first_response_hours DECIMAL(10,2) DEFAULT 0,
			assign_hours    DECIMAL(10,2) DEFAULT 0,
			close_hours     DECIMAL(10,2) DEFAULT 0,
			open_hours      DECIMAL(10,2) DEFAULT 0,
			sla_ids         JSONB DEFAULT '[]',
			sla_reached     BOOL DEFAULT false,
			sla_deadline    TIMESTAMPTZ,
			sla_fail        BOOL DEFAULT false,
			sla_success     BOOL DEFAULT false,
			rating_last_value DECIMAL(5,2) DEFAULT 0,
			email_from      STRING,
			source_id       STRING,
			medium_id       STRING,
			campaign_id     STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS helpdesk_sla (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			team_id     STRING NOT NULL,
			company_id  STRING,
			stage_id    STRING NOT NULL,
			priority    STRING DEFAULT '0',
			tag_ids     JSONB DEFAULT '[]',
			ticket_type_ids JSONB DEFAULT '[]',
			time_days   INT DEFAULT 0,
			time_hours  INT DEFAULT 0,
			time_minutes INT DEFAULT 0,
			exclude_stage_ids JSONB DEFAULT '[]',
			is_active   BOOL NOT NULL DEFAULT true,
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
