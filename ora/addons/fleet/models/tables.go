// Package models contains the database schema for the fleet module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all fleet-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS fleet_vehicle_brands (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			image_url   STRING,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS fleet_vehicle_models (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			brand_id        STRING NOT NULL,
			manager_id      STRING,
			vehicle_type    STRING DEFAULT 'car',
			transmission    STRING DEFAULT 'manual',
			fuel_type       STRING DEFAULT 'gasoline',
			horsepower      INT DEFAULT 0,
			horsepower_tax  DECIMAL(10,2) DEFAULT 0,
			power           INT DEFAULT 0,
			co2             DECIMAL(10,2) DEFAULT 0,
			co2_standard    STRING,
			electric_assistance BOOL DEFAULT false,
			default_car_value DECIMAL(18,2) DEFAULT 0,
			default_co2     DECIMAL(10,2) DEFAULT 0,
			default_fuel_type STRING DEFAULT 'gasoline',
			image_url       STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS fleet_vehicle_states (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			sequence    INT DEFAULT 10,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS fleet_vehicles (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			license_plate   STRING,
			vin_sn          STRING,
			model_id        STRING,
			brand_id        STRING,
			driver_id       STRING,
			future_driver_id STRING,
			driver_employee_id STRING,
			company_id      STRING,
			manager_id      STRING,
			state_id        STRING,
			tag_ids         JSONB DEFAULT '[]',
			plan_to_change_car BOOL DEFAULT false,
			plan_to_change_bike BOOL DEFAULT false,
			acquisition_date DATE,
			first_contract_date DATE,
			color           STRING,
			location        STRING,
			seats           INT DEFAULT 5,
			doors           INT DEFAULT 5,
			model_year      STRING,
			transmission    STRING DEFAULT 'manual',
			fuel_type       STRING DEFAULT 'gasoline',
			horsepower      INT DEFAULT 0,
			horsepower_tax  DECIMAL(10,2) DEFAULT 0,
			power           INT DEFAULT 0,
			co2             DECIMAL(10,2) DEFAULT 0,
			co2_standard    STRING,
			car_value       DECIMAL(18,2) DEFAULT 0,
			net_car_value   DECIMAL(18,2) DEFAULT 0,
			residual_value  DECIMAL(18,2) DEFAULT 0,
			odometer        DECIMAL(18,2) DEFAULT 0,
			odometer_unit   STRING DEFAULT 'kilometers',
			image_url       STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS fleet_vehicle_odometer (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			vehicle_id  STRING NOT NULL,
			date        DATE DEFAULT CURRENT_DATE,
			value       DECIMAL(18,2) NOT NULL DEFAULT 0,
			unit        STRING DEFAULT 'kilometers',
			driver_id   STRING,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS fleet_service_types (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			category    STRING DEFAULT 'service',
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS fleet_vehicle_log_services (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			vehicle_id      STRING NOT NULL,
			service_type_id STRING,
			vendor_id       STRING,
			company_id      STRING,
			manager_id      STRING,
			description     TEXT,
			date            DATE DEFAULT CURRENT_DATE,
			amount          DECIMAL(18,2) NOT NULL DEFAULT 0,
			odometer        DECIMAL(18,2) DEFAULT 0,
			odometer_unit   STRING DEFAULT 'kilometers',
			state           STRING DEFAULT 'new',
			notes           TEXT,
			purchaser_id    STRING,
			inv_ref         STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS fleet_vehicle_log_contracts (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			vehicle_id      STRING NOT NULL,
			cost_subtype_id STRING,
			company_id      STRING,
			name            STRING,
			insurer_id      STRING,
			purchaser_id    STRING,
			ins_ref         STRING,
			start_date      DATE DEFAULT CURRENT_DATE,
			expiration_date DATE,
			cost_generated  DECIMAL(18,2) DEFAULT 0,
			cost_frequency  STRING DEFAULT 'monthly',
			state           STRING DEFAULT 'futur',
			notes           TEXT,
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
