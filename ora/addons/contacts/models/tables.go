// Package models defines the database tables for the contacts module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all contacts-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS res_partners (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			display_name    STRING,
			ref             STRING,
			lang            STRING DEFAULT 'en_US',
			tz              STRING,
			user_id         STRING,
			vat             STRING,
			company_registry STRING,
			company_id      STRING,
			company_name    STRING,
			company_type    STRING DEFAULT 'person',
			is_company      BOOL DEFAULT false,
			type            STRING DEFAULT 'contact',
			parent_id       STRING,
			child_ids       JSONB DEFAULT '[]',
			category_id     JSONB DEFAULT '[]',
			title           STRING,
			function        STRING,
			street          STRING,
			street2         STRING,
			city            STRING,
			state_id        STRING,
			zip             STRING,
			country_id      STRING,
			country_code    STRING,
			partner_latitude DECIMAL(16,8) DEFAULT 0,
			partner_longitude DECIMAL(16,8) DEFAULT 0,
			email           STRING,
			email_formatted STRING,
			phone           STRING,
			mobile          STRING,
			website         STRING,
			image_1920      BYTEA,
			image_128       BYTEA,
			color           INT DEFAULT 0,
			employee        BOOL DEFAULT false,
			is_public       BOOL DEFAULT false,
			industry_id     STRING,
			pricelist_id    STRING,
			property_payment_term_id STRING,
			property_supplier_payment_term_id STRING,
			property_account_position_id STRING,
			property_account_receivable_id STRING,
			property_account_payable_id STRING,
			property_stock_customer STRING,
			property_stock_supplier STRING,
			property_product_pricelist STRING,
			credit          DECIMAL(20,4) DEFAULT 0,
			credit_limit    DECIMAL(20,4) DEFAULT 0,
			debit           DECIMAL(20,4) DEFAULT 0,
			debit_limit     DECIMAL(20,4) DEFAULT 0,
			total_invoiced  DECIMAL(20,4) DEFAULT 0,
			currency_id     STRING,
			bank_ids        JSONB DEFAULT '[]',
			barcode         STRING,
			signup_token    STRING,
			signup_type     STRING,
			signup_expiration TIMESTAMPTZ,
			partner_share   BOOL DEFAULT true,
			commercial_partner_id STRING,
			commercial_company_name STRING,
			team_id         STRING,
			sale_warn       STRING DEFAULT 'no-message',
			sale_warn_msg   TEXT,
			purchase_warn   STRING DEFAULT 'no-message',
			purchase_warn_msg TEXT,
			invoice_warn    STRING DEFAULT 'no-message',
			invoice_warn_msg TEXT,
			picking_warn    STRING DEFAULT 'no-message',
			picking_warn_msg TEXT,
			supplier_rank   INT DEFAULT 0,
			customer_rank   INT DEFAULT 0,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS res_partner_addresses (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			partner_id  STRING NOT NULL,
			type        STRING DEFAULT 'other',
			name        STRING,
			street      STRING,
			street2     STRING,
			city        STRING,
			state_id    STRING,
			zip         STRING,
			country_id  STRING,
			phone       STRING,
			email       STRING,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS res_partner_banks (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			partner_id      STRING NOT NULL,
			acc_number      STRING NOT NULL,
			acc_holder_name STRING,
			sanitized_acc_number STRING,
			bank_id         STRING,
			bank_name       STRING,
			bank_bic        STRING,
			sequence        INT DEFAULT 10,
			currency_id     STRING,
			company_id      STRING,
			allow_out_payment BOOL DEFAULT false,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS res_partner_categories (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			color       INT DEFAULT 0,
			parent_id   STRING,
			child_ids   JSONB DEFAULT '[]',
			partner_ids JSONB DEFAULT '[]',
			is_active   BOOL NOT NULL DEFAULT true,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS res_partner_titles (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			shortcut    STRING,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS res_partner_industries (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			full_name   STRING,
			is_active   BOOL NOT NULL DEFAULT true,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS res_banks (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			bic         STRING,
			street      STRING,
			street2     STRING,
			city        STRING,
			state       STRING,
			zip         STRING,
			country     STRING,
			email       STRING,
			phone       STRING,
			is_active   BOOL NOT NULL DEFAULT true,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS res_countries (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			code            STRING UNIQUE,
			address_format  TEXT,
			address_view_id STRING,
			currency_id     STRING,
			phone_code      INT,
			name_position   STRING DEFAULT 'before',
			vat_label       STRING DEFAULT 'Tax ID',
			state_required  BOOL DEFAULT false,
			zip_required    BOOL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS res_country_states (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			code        STRING NOT NULL,
			country_id  STRING NOT NULL,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS res_currencies (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			symbol          STRING NOT NULL,
			full_name       STRING,
			position        STRING DEFAULT 'after',
			rounding        DECIMAL(10,6) DEFAULT 0.01,
			decimal_places  INT DEFAULT 2,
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
