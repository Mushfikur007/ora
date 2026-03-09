// Package models defines the database tables for the website module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all website-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS websites (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			domain          STRING,
			company_id      STRING,
			default_lang_id STRING,
			language_ids    JSONB DEFAULT '[]',
			sequence        INT DEFAULT 10,
			auto_redirect_lang BOOL DEFAULT true,
			social_twitter  STRING,
			social_facebook STRING,
			social_github   STRING,
			social_linkedin STRING,
			social_youtube  STRING,
			social_instagram STRING,
			social_tiktok   STRING,
			google_analytics_key STRING,
			google_search_console STRING,
			google_maps_api_key STRING,
			plausible_shared_key STRING,
			cdn_activated   BOOL DEFAULT false,
			cdn_url         STRING,
			cdn_filters     TEXT,
			favicon         BYTEA,
			logo            BYTEA,
			theme_id        STRING,
			homepage_url    STRING DEFAULT '/',
			cookies_bar     BOOL DEFAULT true,
			configurator_done BOOL DEFAULT false,
			auth_signup_uninvited STRING DEFAULT 'b2c',
			crm_default_team_id STRING,
			shop_ppg        INT DEFAULT 20,
			shop_ppr        INT DEFAULT 4,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS website_pages (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			url             STRING NOT NULL,
			website_id      STRING,
			view_id         STRING,
			is_published    BOOL DEFAULT false,
			date_publish    TIMESTAMPTZ,
			header_overlay  BOOL DEFAULT false,
			header_color    STRING,
			header_visible  BOOL DEFAULT true,
			footer_visible  BOOL DEFAULT true,
			arch            TEXT,
			arch_db         TEXT,
			cache_time      INT DEFAULT 3600,
			cache_key_expr  STRING,
			website_meta_title STRING,
			website_meta_description TEXT,
			website_meta_keywords STRING,
			website_meta_og_img STRING,
			seo_name        STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS website_menus (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			url         STRING,
			new_window  BOOL DEFAULT false,
			sequence    INT DEFAULT 10,
			parent_id   STRING,
			page_id     STRING,
			website_id  STRING,
			is_mega_menu BOOL DEFAULT false,
			mega_menu_content TEXT,
			mega_menu_classes STRING,
			is_visible  BOOL NOT NULL DEFAULT true,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS website_visitors (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING,
			website_id      STRING,
			partner_id      STRING,
			access_token    STRING,
			lang_id         STRING,
			country_id      STRING,
			timezone        STRING,
			email           STRING,
			mobile          STRING,
			page_count      INT DEFAULT 0,
			visit_count     INT DEFAULT 0,
			last_connection_datetime TIMESTAMPTZ,
			visitor_page_ids JSONB DEFAULT '[]',
			is_connected    BOOL DEFAULT false,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS website_redirects (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			url_from        STRING NOT NULL,
			url_to          STRING NOT NULL,
			redirect_type   STRING DEFAULT '301',
			website_id      STRING,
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
