// Package data provides seed data for the stock module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records for the stock module.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		// Product Categories
		`INSERT INTO stock_product_categories (id, name, complete_name) VALUES
			('categ-all', 'All', 'All'),
			('categ-consumable', 'Consumable', 'All / Consumable'),
			('categ-storable', 'Storable', 'All / Storable')
		ON CONFLICT DO NOTHING`,

		// Products
		`INSERT INTO stock_products (id, name, sku, product_type, categ_id, list_price, standard_price) VALUES
			('prod-widget', 'Widget', 'WDG-001', 'consu', 'categ-consumable', 25.00, 12.50),
			('prod-gadget', 'Gadget', 'GDG-001', 'product', 'categ-storable', 99.99, 45.00),
			('prod-bolt', 'Steel Bolt M8', 'BLT-M8', 'product', 'categ-storable', 0.50, 0.15)
		ON CONFLICT DO NOTHING`,

		// Warehouses
		`INSERT INTO stock_warehouses (id, name, code) VALUES
			('wh-main', 'Main Warehouse', 'WH'),
			('wh-secondary', 'Secondary Warehouse', 'WH2')
		ON CONFLICT DO NOTHING`,

		// Locations
		`INSERT INTO stock_locations (id, name, complete_name, usage) VALUES
			('loc-stock', 'Stock', 'WH/Stock', 'internal'),
			('loc-input', 'Input', 'WH/Input', 'internal'),
			('loc-output', 'Output', 'WH/Output', 'internal')
		ON CONFLICT DO NOTHING`,

		// Lots
		`INSERT INTO stock_lots (id, name, product_id) VALUES
			('lot-001', 'LOT-2026-001', 'prod-gadget'),
			('lot-002', 'LOT-2026-002', 'prod-bolt')
		ON CONFLICT DO NOTHING`,

		// UoM
		`INSERT INTO stock_uom (id, name, uom_type, factor, rounding) VALUES
			('uom-unit', 'Units', 'reference', 1, 0.01),
			('uom-kg', 'kg', 'reference', 1, 0.001),
			('uom-dozen', 'Dozen', 'bigger', 12, 0.01)
		ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
