// Package data provides seed data for the expense module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into expense tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO hr_expenses (id, name, employee_id, date, total_amount, state)
		 VALUES
			('exp-001', 'Business Lunch', 'hr-emp-001', '2024-03-15', 45.50, 'reported'),
			('exp-002', 'Flight Ticket', 'hr-emp-002', '2024-03-20', 320.00, 'draft'),
			('exp-003', 'Hotel Room', 'hr-emp-001', '2024-03-21', 150.00, 'approved')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO hr_expense_sheets (id, name, employee_id, state, total_amount, approval_state)
		 VALUES
			('sheet-001', 'March Travel Expenses', 'hr-emp-001', 'approve', 195.50, 'approve'),
			('sheet-002', 'Q1 Misc Expenses', 'hr-emp-002', 'draft', 320.00, 'submit')
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
