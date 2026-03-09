// Package data provides seed data for the sign module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into sign tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO sign_item_roles (id, name, color, sequence)
		 VALUES
			('role-001', 'Customer', 1, 1),
			('role-002', 'Employee', 2, 2),
			('role-003', 'Company', 3, 3)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO sign_item_types (id, name, item_type)
		 VALUES
			('type-001', 'Signature', 'signature'),
			('type-002', 'Initial', 'initial'),
			('type-003', 'Text', 'text'),
			('type-004', 'Date', 'date')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO sign_templates (id, name, num_pages)
		 VALUES
			('tmpl-001', 'NDA Template', 2),
			('tmpl-002', 'Employment Contract', 5),
			('tmpl-003', 'Service Agreement', 3)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
