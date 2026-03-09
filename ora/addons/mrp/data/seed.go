// Package data provides seed data for the mrp module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records for the mrp module.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		// Work Centers
		`INSERT INTO mrp_workcenters (id, name, code, capacity, costs_hour) VALUES
			('wc-assembly', 'Assembly Line', 'ASM', 5, 35.00),
			('wc-paint', 'Paint Shop', 'PNT', 2, 28.00),
			('wc-quality', 'Quality Control', 'QC', 3, 30.00)
		ON CONFLICT DO NOTHING`,

		// BOMs
		`INSERT INTO mrp_boms (id, product_tmpl_id, product_qty, bom_type, code) VALUES
			('bom-gadget', 'prod-gadget', 1, 'normal', 'BOM-GDG-001'),
			('bom-widget', 'prod-widget', 1, 'normal', 'BOM-WDG-001')
		ON CONFLICT DO NOTHING`,

		// BOM Lines
		`INSERT INTO mrp_bom_lines (id, bom_id, product_id, product_qty) VALUES
			('bl-gadget-bolt', 'bom-gadget', 'prod-bolt', 4),
			('bl-gadget-widget', 'bom-gadget', 'prod-widget', 2)
		ON CONFLICT DO NOTHING`,

		// Productions
		`INSERT INTO mrp_productions (id, name, product_id, product_qty, bom_id, state) VALUES
			('mo-001', 'MO/00001', 'prod-gadget', 10, 'bom-gadget', 'confirmed'),
			('mo-002', 'MO/00002', 'prod-widget', 25, 'bom-widget', 'draft')
		ON CONFLICT DO NOTHING`,

		// Routings
		`INSERT INTO mrp_routings (id, name, workcenter_id, bom_id, time_cycle) VALUES
			('rt-asm', 'Assemble Gadget', 'wc-assembly', 'bom-gadget', 15.00),
			('rt-pnt', 'Paint Gadget', 'wc-paint', 'bom-gadget', 30.00)
		ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
