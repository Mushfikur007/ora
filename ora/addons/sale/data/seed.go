// Package data provides seed data for the sale module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into sale tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO sale_orders (id, name, state, partner_id, currency, amount_total)
		 VALUES
			('sale-order-001', 'SO001', 'draft', 'partner-001', 'USD', 1500.00),
			('sale-order-002', 'SO002', 'sale', 'partner-002', 'USD', 3200.50),
			('sale-order-003', 'SO003', 'done', 'partner-003', 'EUR', 750.00)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO sale_order_lines (id, order_id, name, product_id, product_uom_qty, price_unit, price_subtotal)
		 VALUES
			('sale-line-001', 'sale-order-001', 'Widget A', 'product-001', 10, 100.00, 1000.00),
			('sale-line-002', 'sale-order-001', 'Widget B', 'product-002', 5, 100.00, 500.00),
			('sale-line-003', 'sale-order-002', 'Service X', 'product-003', 8, 400.0625, 3200.50)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO sale_order_templates (id, name, is_active, number_of_days)
		 VALUES
			('sale-tmpl-001', 'Standard Quotation', true, 30),
			('sale-tmpl-002', 'Premium Quotation', true, 15)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
