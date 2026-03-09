// Package models defines the database tables for the sign module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all sign-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS sign_templates (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			attachment_id   STRING,
			responsible_id  STRING,
			company_id      STRING,
			num_pages       INT DEFAULT 0,
			favorited_ids   JSONB DEFAULT '[]',
			tag_ids         JSONB DEFAULT '[]',
			color           INT DEFAULT 0,
			redirect_url    STRING,
			redirect_url_text STRING DEFAULT 'Go to Document',
			authorized_ids  JSONB DEFAULT '[]',
			group_ids       JSONB DEFAULT '[]',
			sign_item_ids   JSONB DEFAULT '[]',
			has_sign_requests BOOL DEFAULT false,
			privacy         STRING DEFAULT 'employee',
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS sign_item_types (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			item_type       STRING DEFAULT 'text',
			tip             STRING,
			placeholder     STRING,
			auto_field      STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS sign_item_roles (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			color       INT DEFAULT 0,
			sequence    INT DEFAULT 1,
			auth_method STRING DEFAULT 'none',
			sms_verified BOOL DEFAULT false,
			change_authorized BOOL DEFAULT true,
			is_default  BOOL DEFAULT false,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS sign_template_items (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			template_id     STRING NOT NULL,
			type_id         STRING NOT NULL,
			role_id         STRING,
			required        BOOL DEFAULT true,
			responsible_id  STRING,
			page            INT DEFAULT 1,
			posX            DECIMAL(10,4) DEFAULT 0,
			posY            DECIMAL(10,4) DEFAULT 0,
			width           DECIMAL(10,4) DEFAULT 0,
			height          DECIMAL(10,4) DEFAULT 0,
			alignment       STRING DEFAULT 'center',
			option_ids      JSONB DEFAULT '[]',
			name            STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS sign_requests (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			template_id     STRING NOT NULL,
			reference       STRING,
			access_token    STRING,
			create_uid      STRING,
			company_id      STRING,
			state           STRING DEFAULT 'sent',
			completed_document_attachment_ids JSONB DEFAULT '[]',
			request_item_ids JSONB DEFAULT '[]',
			nb_wait         INT DEFAULT 0,
			nb_closed       INT DEFAULT 0,
			integrity       BOOL DEFAULT false,
			need_my_signature BOOL DEFAULT false,
			cc_partner_ids  JSONB DEFAULT '[]',
			favorited_ids   JSONB DEFAULT '[]',
			color           INT DEFAULT 0,
			communication_company_id STRING,
			subject         STRING,
			message         TEXT,
			message_cc      TEXT,
			validity        TIMESTAMPTZ,
			reminder        INT DEFAULT 0,
			signing_date    TIMESTAMPTZ,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS sign_request_items (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			sign_request_id STRING NOT NULL,
			partner_id      STRING NOT NULL,
			role_id         STRING,
			access_token    STRING,
			access_via_link STRING DEFAULT 'no',
			signing_date    TIMESTAMPTZ,
			state           STRING DEFAULT 'sent',
			is_mail_sent    BOOL DEFAULT false,
			change_authorized BOOL DEFAULT true,
			latitude        DECIMAL(16,8) DEFAULT 0,
			longitude       DECIMAL(16,8) DEFAULT 0,
			signer_email    STRING,
			sms_number      STRING,
			sms_token       STRING,
			frame_value     TEXT,
			frame_has_hash  BOOL DEFAULT false,
			communication_company_id STRING,
			color           INT DEFAULT 0,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS sign_request_item_values (
			id                  STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			sign_request_item_id STRING NOT NULL,
			sign_item_id        STRING NOT NULL,
			value               TEXT,
			frame_value         TEXT,
			frame_has_hash      BOOL DEFAULT false,
			created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS sign_logs (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			sign_request_id STRING NOT NULL,
			sign_request_item_id STRING,
			partner_id      STRING,
			action          STRING NOT NULL,
			log_date        TIMESTAMPTZ DEFAULT now(),
			latitude        DECIMAL(16,8) DEFAULT 0,
			longitude       DECIMAL(16,8) DEFAULT 0,
			ip              STRING,
			token           STRING,
			log_hash        STRING,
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
