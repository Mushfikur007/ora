// Package data provides seed data for the leave module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into leave tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO hr_leave_types (id, name, leave_validation_type, allocation_type, requires_allocation)
		 VALUES
			('lt-001', 'Paid Time Off', 'hr', 'regular', 'yes'),
			('lt-002', 'Sick Leave', 'no_validation', 'no', 'no'),
			('lt-003', 'Unpaid Leave', 'hr', 'regular', 'yes')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO hr_leaves (id, employee_id, holiday_status_id, state, date_from, date_to, number_of_days)
		 VALUES
			('lv-001', 'emp-001', 'lt-001', 'validate', '2026-03-10 00:00:00+00', '2026-03-12 23:59:59+00', 3.00),
			('lv-002', 'emp-002', 'lt-002', 'draft', '2026-03-15 00:00:00+00', '2026-03-15 23:59:59+00', 1.00)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO hr_leave_allocations (id, employee_id, holiday_status_id, state, number_of_days, allocation_type)
		 VALUES
			('alloc-001', 'emp-001', 'lt-001', 'validate', 20.00, 'regular'),
			('alloc-002', 'emp-002', 'lt-001', 'validate', 15.00, 'regular')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO hr_leave_accrual_plans (id, name, transition_mode)
		 VALUES
			('accrual-001', 'Monthly Accrual', 'immediately'),
			('accrual-002', 'Yearly Accrual', 'end_of_accrual')
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
