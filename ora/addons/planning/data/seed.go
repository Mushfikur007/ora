// Package data provides seed data for the planning module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into planning tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO planning_roles (id, name, color, sequence)
		 VALUES
			('plan-role-001', 'Developer', 1, 10),
			('plan-role-002', 'Designer', 2, 20),
			('plan-role-003', 'Project Manager', 3, 30)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO planning_slots (id, name, employee_id, role_id, start_datetime, end_datetime, state)
		 VALUES
			('plan-slot-001', 'Sprint Planning', 'hr-emp-001', 'plan-role-001', '2024-04-01 09:00:00+00', '2024-04-01 17:00:00+00', 'draft'),
			('plan-slot-002', 'Design Review', 'hr-emp-002', 'plan-role-002', '2024-04-02 10:00:00+00', '2024-04-02 12:00:00+00', 'published')
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
