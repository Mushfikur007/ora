// Package models defines the database tables for the mail module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all mail-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS mail_messages (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			subject         STRING,
			date            TIMESTAMPTZ DEFAULT now(),
			body            TEXT,
			message_type    STRING DEFAULT 'notification',
			subtype_id      STRING,
			model           STRING,
			res_id          STRING,
			record_name     STRING,
			parent_id       STRING,
			author_id       STRING,
			author_guest_id STRING,
			email_from      STRING,
			reply_to        STRING,
			reply_to_force_new BOOL DEFAULT false,
			message_id      STRING,
			mail_server_id  STRING,
			is_internal     BOOL DEFAULT false,
			partner_ids     JSONB DEFAULT '[]',
			starred_partner_ids JSONB DEFAULT '[]',
			notification_ids JSONB DEFAULT '[]',
			attachment_ids  JSONB DEFAULT '[]',
			tracking_value_ids JSONB DEFAULT '[]',
			rating_ids      JSONB DEFAULT '[]',
			email_layout_xmlid STRING,
			add_sign        BOOL DEFAULT true,
			pinned_at       TIMESTAMPTZ,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS mail_channels (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			channel_type    STRING DEFAULT 'channel',
			description     TEXT,
			uuid            STRING,
			group_public_id STRING,
			image_128       BYTEA,
			avatar_128      BYTEA,
			channel_partner_ids JSONB DEFAULT '[]',
			channel_member_ids JSONB DEFAULT '[]',
			is_member       BOOL DEFAULT false,
			member_count    INT DEFAULT 0,
			sfu_channel_uuid STRING,
			sfu_server_url  STRING,
			default_display_mode STRING,
			allow_public_upload BOOL DEFAULT false,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS mail_activities (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			res_model       STRING NOT NULL,
			res_id          STRING NOT NULL,
			res_name        STRING,
			activity_type_id STRING NOT NULL,
			summary         STRING,
			note            TEXT,
			date_deadline   TIMESTAMPTZ NOT NULL,
			automated       BOOL DEFAULT false,
			user_id         STRING NOT NULL,
			request_partner_id STRING,
			recommended_activity_type_id STRING,
			previous_activity_type_id STRING,
			has_feedback    BOOL DEFAULT false,
			date_done       TIMESTAMPTZ,
			feedback        TEXT,
			chaining_type   STRING DEFAULT 'suggest',
			calendar_event_id STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS mail_activity_types (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			summary         STRING,
			sequence        INT DEFAULT 10,
			res_model       STRING,
			category        STRING DEFAULT 'default',
			decoration_type STRING DEFAULT 'warning',
			icon            STRING,
			delay_count     INT DEFAULT 0,
			delay_unit      STRING DEFAULT 'days',
			delay_from      STRING DEFAULT 'previous_activity_update',
			chaining_type   STRING DEFAULT 'suggest',
			suggest_next_action_ids JSONB DEFAULT '[]',
			triggered_next_type_id STRING,
			mail_template_ids JSONB DEFAULT '[]',
			default_user_id STRING,
			default_note    TEXT,
			keep_done       BOOL DEFAULT false,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS mail_templates (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			model_id        STRING,
			model           STRING,
			subject         STRING,
			body_html       TEXT,
			email_from      STRING,
			email_to        STRING,
			partner_to      STRING,
			email_cc        STRING,
			reply_to        STRING,
			mail_server_id  STRING,
			report_template_ids JSONB DEFAULT '[]',
			report_name     STRING,
			use_default_to  BOOL DEFAULT false,
			lang            STRING,
			auto_delete     BOOL DEFAULT false,
			scheduled_date  STRING,
			description     TEXT,
			template_fs     STRING,
			ref_ir_act_window STRING,
			attachment_ids  JSONB DEFAULT '[]',
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS mail_aliases (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			alias_name      STRING,
			alias_model_id  STRING NOT NULL,
			alias_user_id   STRING,
			alias_defaults  JSONB DEFAULT '{}',
			alias_force_thread_id STRING,
			alias_parent_model_id STRING,
			alias_parent_thread_id STRING,
			alias_contact    STRING DEFAULT 'everyone',
			alias_incoming_local BOOL DEFAULT false,
			alias_bounced_content TEXT,
			alias_status     STRING DEFAULT 'not_tested',
			created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS mail_notifications (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			mail_message_id STRING NOT NULL,
			res_partner_id  STRING,
			notification_type STRING DEFAULT 'inbox',
			notification_status STRING DEFAULT 'ready',
			is_read         BOOL DEFAULT false,
			read_date       TIMESTAMPTZ,
			failure_type    STRING,
			failure_reason  TEXT,
			letter_id       STRING,
			sms_id          STRING,
			sms_number      STRING,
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
