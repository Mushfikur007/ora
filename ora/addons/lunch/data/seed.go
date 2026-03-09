// Package data provides seed data for the lunch module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into lunch tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO lunch_suppliers (id, name, send_by, delivery)
		 VALUES
			('lunch-sup-001', 'Pizza Palace', 'email', 'delivery'),
			('lunch-sup-002', 'Sushi Express', 'phone', 'delivery'),
			('lunch-sup-003', 'Sandwich Shop', 'phone', 'no_delivery')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO lunch_product_categories (id, name)
		 VALUES
			('lunch-cat-001', 'Pizza'),
			('lunch-cat-002', 'Sushi'),
			('lunch-cat-003', 'Sandwiches')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO lunch_products (id, name, category_id, supplier_id, price)
		 VALUES
			('lunch-prod-001', 'Margherita Pizza', 'lunch-cat-001', 'lunch-sup-001', 12.50),
			('lunch-prod-002', 'California Roll', 'lunch-cat-002', 'lunch-sup-002', 9.00),
			('lunch-prod-003', 'Club Sandwich', 'lunch-cat-003', 'lunch-sup-003', 8.50)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO lunch_locations (id, name, address)
		 VALUES
			('lunch-loc-001', 'Main Office', '123 Business Ave'),
			('lunch-loc-002', 'Branch Office', '456 Commerce St')
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
