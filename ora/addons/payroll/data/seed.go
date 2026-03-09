// Package data provides seed data for the payroll module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into payroll tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO payroll_structure_types (id, name, wage_type)
		 VALUES
			('pst-001', 'Regular Employee', 'monthly'),
			('pst-002', 'Contractor', 'hourly')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO payroll_structures (id, name, code, type_id, schedule_pay)
		 VALUES
			('ps-001', 'Base Structure', 'BASE', 'pst-001', 'monthly'),
			('ps-002', 'Contractor Structure', 'CONT', 'pst-002', 'monthly')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO payroll_payslips (id, name, employee_id, state, date_from, date_to, net_wage)
		 VALUES
			('payslip-001', 'SLIP/2024/001', 'hr-emp-001', 'done', '2024-01-01', '2024-01-31', 4200.00),
			('payslip-002', 'SLIP/2024/002', 'hr-emp-002', 'draft', '2024-02-01', '2024-02-29', 5500.00)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO payroll_rule_categories (id, name, code)
		 VALUES
			('prc-001', 'Basic', 'BASIC'),
			('prc-002', 'Allowance', 'ALW'),
			('prc-003', 'Deduction', 'DED')
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
