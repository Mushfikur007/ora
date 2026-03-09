// Package data provides seed data for the attendance module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into attendance tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO hr_attendances (id, employee_id, check_in, check_out, worked_hours, overtime_hours, in_mode)
		 VALUES
			('att-001', 'emp-001', '2026-03-09 08:00:00+00', '2026-03-09 17:00:00+00', 8.00, 0.00, 'systray'),
			('att-002', 'emp-002', '2026-03-09 07:30:00+00', '2026-03-09 18:00:00+00', 9.50, 1.50, 'manual'),
			('att-003', 'emp-003', '2026-03-09 09:00:00+00', NULL, 0.00, 0.00, 'kiosk')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO hr_attendance_overtime (id, employee_id, date, duration, duration_real, adjustment)
		 VALUES
			('ot-001', 'emp-002', '2026-03-09', 1.50, 1.50, false),
			('ot-002', 'emp-001', '2026-03-08', 2.00, 2.00, true)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
