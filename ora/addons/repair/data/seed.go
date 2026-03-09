// Package data provides seed data for the repair module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records for the repair module.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		// Repair Tags
		`INSERT INTO repair_tags (id, name) VALUES
			('rtag-warranty', 'Warranty'),
			('rtag-urgent', 'Urgent'),
			('rtag-internal', 'Internal')
		ON CONFLICT DO NOTHING`,

		// Repair Orders
		`INSERT INTO repair_orders (id, name, product_id, location_id, state, priority) VALUES
			('ro-001', 'RO/0001', 'product-demo-1', 'loc-stock', 'draft', '0'),
			('ro-002', 'RO/0002', 'product-demo-2', 'loc-stock', 'confirmed', '1')
		ON CONFLICT DO NOTHING`,

		// Repair Order Lines
		`INSERT INTO repair_order_lines (id, repair_id, name, type, product_uom_qty, price_unit) VALUES
			('rol-001', 'ro-001', 'Replace screen', 'add', 1, 150.00),
			('rol-002', 'ro-001', 'Labor charge', 'add', 1, 50.00)
		ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
