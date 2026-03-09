// Package models defines the database tables for the lunch module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all lunch-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS lunch_suppliers (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			partner_id      STRING,
			company_id      STRING,
			send_by         STRING DEFAULT 'phone',
			delivery        STRING DEFAULT 'delivery',
			automatic_email_time DECIMAL(10,2) DEFAULT 10,
			responsible_id  STRING,
			moment          STRING DEFAULT 'am',
			available_location_ids JSONB DEFAULT '[]',
			recurrency_monday BOOL DEFAULT true,
			recurrency_tuesday BOOL DEFAULT true,
			recurrency_wednesday BOOL DEFAULT true,
			recurrency_thursday BOOL DEFAULT true,
			recurrency_friday BOOL DEFAULT true,
			recurrency_saturday BOOL DEFAULT false,
			recurrency_sunday BOOL DEFAULT false,
			phone           STRING,
			email           STRING,
			street          STRING,
			street2         STRING,
			city            STRING,
			state_id        STRING,
			zip             STRING,
			country_id      STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS lunch_product_categories (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			company_id  STRING,
			image_128   BYTEA,
			topping_label_1 STRING DEFAULT 'Extras',
			topping_label_2 STRING DEFAULT 'Beverages',
			topping_label_3 STRING DEFAULT 'Extra Label 3',
			topping_ids_1 JSONB DEFAULT '[]',
			topping_ids_2 JSONB DEFAULT '[]',
			topping_ids_3 JSONB DEFAULT '[]',
			topping_quantity_1 STRING DEFAULT '0_more',
			topping_quantity_2 STRING DEFAULT '0_more',
			topping_quantity_3 STRING DEFAULT '0_more',
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS lunch_products (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			category_id     STRING,
			supplier_id     STRING,
			company_id      STRING,
			description     TEXT,
			price           DECIMAL(20,4) NOT NULL DEFAULT 0,
			image_128       BYTEA,
			image_1920      BYTEA,
			new_until       TIMESTAMPTZ,
			favorite_user_ids JSONB DEFAULT '[]',
			is_favorite     BOOL DEFAULT false,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS lunch_orders (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			user_id         STRING NOT NULL,
			product_id      STRING NOT NULL,
			product_name    STRING,
			product_description TEXT,
			category_id     STRING,
			supplier_id     STRING,
			company_id      STRING,
			date            TIMESTAMPTZ DEFAULT now(),
			order_id        STRING,
			price           DECIMAL(20,4) DEFAULT 0,
			quantity        INT DEFAULT 1,
			state           STRING DEFAULT 'new',
			note            TEXT,
			lunch_location_id STRING,
			topping_label_1 STRING,
			topping_label_2 STRING,
			topping_label_3 STRING,
			topping_ids_1   JSONB DEFAULT '[]',
			topping_ids_2   JSONB DEFAULT '[]',
			topping_ids_3   JSONB DEFAULT '[]',
			display_toppings STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS lunch_alerts (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			mode            STRING DEFAULT 'alert',
			recipients      STRING DEFAULT 'everyone',
			notification_time DECIMAL(10,2) DEFAULT 10,
			notification_moment STRING DEFAULT 'am',
			until           TIMESTAMPTZ,
			monday          BOOL DEFAULT true,
			tuesday         BOOL DEFAULT true,
			wednesday       BOOL DEFAULT true,
			thursday        BOOL DEFAULT true,
			friday          BOOL DEFAULT true,
			saturday        BOOL DEFAULT false,
			sunday          BOOL DEFAULT false,
			message         TEXT,
			location_ids    JSONB DEFAULT '[]',
			company_id      STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS lunch_locations (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			address     STRING,
			company_id  STRING,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS lunch_cashmoves (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			user_id     STRING NOT NULL,
			amount      DECIMAL(20,4) DEFAULT 0,
			date        TIMESTAMPTZ DEFAULT now(),
			description STRING,
			company_id  STRING,
			currency_id STRING,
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
