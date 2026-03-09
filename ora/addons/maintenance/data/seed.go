// Package data provides seed data for the maintenance module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records for the maintenance module.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		// Categories
		`INSERT INTO maintenance_equipment_categories (id, name, color) VALUES
			('cat-computers', 'Computers', 1),
			('cat-printers', 'Printers', 2),
			('cat-hvac', 'HVAC', 3)
		ON CONFLICT DO NOTHING`,

		// Stages
		`INSERT INTO maintenance_stages (id, name, sequence, done) VALUES
			('stage-new', 'New Request', 1, false),
			('stage-progress', 'In Progress', 5, false),
			('stage-done', 'Done', 10, true)
		ON CONFLICT DO NOTHING`,

		// Equipment
		`INSERT INTO maintenance_equipment (id, name, category_id, serial_no) VALUES
			('equip-laptop1', 'Laptop Dell #1', 'cat-computers', 'SN-DELL-001'),
			('equip-printer1', 'HP LaserJet #1', 'cat-printers', 'SN-HP-001')
		ON CONFLICT DO NOTHING`,

		// Requests
		`INSERT INTO maintenance_requests (id, name, equipment_id, stage_id, priority, maintenance_type) VALUES
			('req-001', 'Laptop screen replacement', 'equip-laptop1', 'stage-new', '1', 'corrective'),
			('req-002', 'Printer maintenance', 'equip-printer1', 'stage-progress', '0', 'preventive')
		ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
