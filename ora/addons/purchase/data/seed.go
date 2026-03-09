// Package data provides seed data for the purchase module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into purchase tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO purchase_orders (id, name, state, partner_id, currency, amount_total)
		 VALUES
			('purchase-order-001', 'PO001', 'draft', 'vendor-001', 'USD', 4500.00),
			('purchase-order-002', 'PO002', 'purchase', 'vendor-002', 'USD', 12000.00),
			('purchase-order-003', 'PO003', 'done', 'vendor-003', 'EUR', 890.75)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO purchase_order_lines (id, order_id, name, product_id, product_qty, price_unit, price_subtotal)
		 VALUES
			('purchase-line-001', 'purchase-order-001', 'Raw Material A', 'product-010', 100, 30.00, 3000.00),
			('purchase-line-002', 'purchase-order-001', 'Raw Material B', 'product-011', 50, 30.00, 1500.00),
			('purchase-line-003', 'purchase-order-002', 'Component X', 'product-012', 200, 60.00, 12000.00)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
