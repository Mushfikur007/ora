// Package data provides seed data for the pos module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into pos tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO pos_configs (id, name, is_active)
		 VALUES
			('posconf-001', 'Main POS', true),
			('posconf-002', 'Bar POS', true)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO pos_sessions (id, name, config_id, user_id, state)
		 VALUES
			('possess-001', 'POS/001', 'posconf-001', 'user-001', 'opened'),
			('possess-002', 'POS/002', 'posconf-002', 'user-002', 'closed')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO pos_orders (id, name, session_id, partner_id, amount_total, state)
		 VALUES
			('posord-001', 'Order 00001-001-0001', 'possess-001', 'partner-001', 45.00, 'paid'),
			('posord-002', 'Order 00001-001-0002', 'possess-001', NULL, 12.50, 'paid')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO pos_order_lines (id, order_id, product_id, qty, price_unit)
		 VALUES
			('posol-001', 'posord-001', 'prod-001', 2, 15.00),
			('posol-002', 'posord-001', 'prod-002', 1, 15.00),
			('posol-003', 'posord-002', 'prod-003', 1, 12.50)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO pos_payment_methods (id, name, type)
		 VALUES
			('pospm-001', 'Cash', 'cash'),
			('pospm-002', 'Credit Card', 'bank')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO pos_payments (id, order_id, payment_method_id, amount)
		 VALUES
			('pospay-001', 'posord-001', 'pospm-001', 45.00),
			('pospay-002', 'posord-002', 'pospm-002', 12.50)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO pos_categories (id, name, sequence)
		 VALUES
			('poscat-001', 'Food', 1),
			('poscat-002', 'Drinks', 2),
			('poscat-003', 'Desserts', 3)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
