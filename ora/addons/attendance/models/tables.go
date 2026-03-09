// Package models defines the database tables for the attendance module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all attendance-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS hr_attendances (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			employee_id STRING NOT NULL,
			check_in    TIMESTAMPTZ NOT NULL DEFAULT now(),
			check_out   TIMESTAMPTZ,
			worked_hours DECIMAL(10,2) DEFAULT 0,
			overtime_hours DECIMAL(10,2) DEFAULT 0,
			in_mode     STRING DEFAULT 'systray',
			out_mode    STRING,
			in_ip_address STRING,
			out_ip_address STRING,
			in_country_name STRING,
			out_country_name STRING,
			in_city     STRING,
			out_city    STRING,
			in_latitude DECIMAL(10,6),
			in_longitude DECIMAL(10,6),
			out_latitude DECIMAL(10,6),
			out_longitude DECIMAL(10,6),
			in_browser  STRING,
			out_browser STRING,
			reason      STRING,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS hr_attendance_overtime (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			employee_id STRING NOT NULL,
			date        DATE NOT NULL,
			duration    DECIMAL(10,2) NOT NULL DEFAULT 0,
			duration_real DECIMAL(10,2) DEFAULT 0,
			adjustment  BOOL DEFAULT false,
			company_id  STRING,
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
