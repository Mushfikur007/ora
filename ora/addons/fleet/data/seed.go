// Package data provides seed data for the fleet module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records for the fleet module.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		// Brands
		`INSERT INTO fleet_vehicle_brands (id, name) VALUES
			('brand-toyota', 'Toyota'),
			('brand-ford', 'Ford'),
			('brand-tesla', 'Tesla')
		ON CONFLICT DO NOTHING`,

		// Vehicle Models
		`INSERT INTO fleet_vehicle_models (id, name, brand_id, vehicle_type) VALUES
			('model-corolla', 'Corolla', 'brand-toyota', 'car'),
			('model-f150', 'F-150', 'brand-ford', 'car'),
			('model-model3', 'Model 3', 'brand-tesla', 'car')
		ON CONFLICT DO NOTHING`,

		// Vehicle States
		`INSERT INTO fleet_vehicle_states (id, name, sequence) VALUES
			('state-new', 'New', 1),
			('state-active', 'Active', 5),
			('state-repair', 'In Repair', 10)
		ON CONFLICT DO NOTHING`,

		// Vehicles
		`INSERT INTO fleet_vehicles (id, name, license_plate, model_id, brand_id, state_id) VALUES
			('veh-001', 'Toyota Corolla #1', 'ABC-1234', 'model-corolla', 'brand-toyota', 'state-active'),
			('veh-002', 'Ford F-150 #1', 'XYZ-5678', 'model-f150', 'brand-ford', 'state-active')
		ON CONFLICT DO NOTHING`,

		// Service Types
		`INSERT INTO fleet_service_types (id, name, category) VALUES
			('stype-oil', 'Oil Change', 'service'),
			('stype-tire', 'Tire Rotation', 'service')
		ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
