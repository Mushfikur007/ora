// Package models defines the database tables for the documents module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all document-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS document_folders (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			parent_folder_id STRING,
			company_id      STRING,
			group_ids       JSONB DEFAULT '[]',
			read_group_ids  JSONB DEFAULT '[]',
			user_specific   BOOL DEFAULT false,
			user_specific_write BOOL DEFAULT false,
			sequence        INT DEFAULT 10,
			description     TEXT,
			facet_ids       JSONB DEFAULT '[]',
			children_folder_ids JSONB DEFAULT '[]',
			document_ids    JSONB DEFAULT '[]',
			action_count    INT DEFAULT 0,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS documents (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			folder_id       STRING NOT NULL,
			owner_id        STRING,
			partner_id      STRING,
			company_id      STRING,
			type            STRING DEFAULT 'binary',
			url             STRING,
			mimetype        STRING,
			file_size       INT DEFAULT 0,
			checksum        STRING,
			attachment_id   STRING,
			attachment_name STRING,
			attachment_type STRING,
			datas           BYTEA,
			index_content   TEXT,
			description     TEXT,
			tag_ids         JSONB DEFAULT '[]',
			res_model       STRING,
			res_id          STRING,
			res_name        STRING,
			lock_uid        STRING,
			is_locked       BOOL DEFAULT false,
			favorited_ids   JSONB DEFAULT '[]',
			is_favorited    BOOL DEFAULT false,
			activity_ids    JSONB DEFAULT '[]',
			access_internal STRING DEFAULT 'edit',
			access_via_link STRING DEFAULT 'none',
			is_access_via_link_hidden BOOL DEFAULT false,
			access_ids      JSONB DEFAULT '[]',
			request_activity_id STRING,
			available_rule_ids JSONB DEFAULT '[]',
			thumbnail       BYTEA,
			thumbnail_status STRING DEFAULT 'no_thumbnail',
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS document_shares (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING,
			folder_id       STRING NOT NULL,
			owner_id        STRING,
			type            STRING DEFAULT 'ids',
			document_ids    JSONB DEFAULT '[]',
			domain          TEXT,
			tag_ids         JSONB DEFAULT '[]',
			access_token    STRING,
			date_deadline   TIMESTAMPTZ,
			state           STRING DEFAULT 'live',
			action          STRING DEFAULT 'download',
			include_sub_folders BOOL DEFAULT false,
			activity_option BOOL DEFAULT false,
			activity_type_id STRING,
			activity_summary STRING,
			activity_date_deadline_range INT DEFAULT 0,
			activity_date_deadline_range_type STRING DEFAULT 'days',
			activity_user_id STRING,
			activity_note   TEXT,
			upload_option   BOOL DEFAULT false,
			alias_id        STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS document_facets (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			tooltip     STRING,
			sequence    INT DEFAULT 10,
			folder_id   STRING,
			tag_ids     JSONB DEFAULT '[]',
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS document_tags (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			facet_id    STRING NOT NULL,
			sequence    INT DEFAULT 10,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS document_workflow_rules (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			domain          TEXT,
			note            TEXT,
			folder_id       STRING,
			tag_action_ids  JSONB DEFAULT '[]',
			remove_tag_ids  JSONB DEFAULT '[]',
			required_tag_ids JSONB DEFAULT '[]',
			excluded_tag_ids JSONB DEFAULT '[]',
			limited_to_single_record BOOL DEFAULT false,
			criteria_partner_id STRING,
			criteria_owner_id STRING,
			create_model    STRING,
			actions_ids     JSONB DEFAULT '[]',
			sequence        INT DEFAULT 10,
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
