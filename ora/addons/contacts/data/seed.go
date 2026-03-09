// Package data provides seed data for the contacts module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into contacts tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO res_partners (id, name, email, phone, company_type, is_company)
		 VALUES
			('partner-001', 'Acme Corporation', 'info@acme.com', '+1-555-0100', 'company', true),
			('partner-002', 'Jane Smith', 'jane.smith@example.com', '+1-555-0101', 'person', false),
			('partner-003', 'John Doe', 'john.doe@example.com', '+1-555-0102', 'person', false)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO res_partner_categories (id, name, color)
		 VALUES
			('cat-001', 'Customer', 1),
			('cat-002', 'Supplier', 2),
			('cat-003', 'Prospect', 3)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO res_partner_titles (id, name, shortcut)
		 VALUES
			('title-001', 'Mister', 'Mr.'),
			('title-002', 'Miss', 'Ms.'),
			('title-003', 'Doctor', 'Dr.')
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
