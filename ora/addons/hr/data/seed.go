// Package data provides seed data for the hr module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into hr tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO hr_departments (id, name, manager_id)
		 VALUES
			('hr-dept-001', 'Engineering', NULL),
			('hr-dept-002', 'Human Resources', NULL),
			('hr-dept-003', 'Sales', NULL)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO hr_jobs (id, name, department_id, no_of_recruitment, expected_employees)
		 VALUES
			('hr-job-001', 'Software Engineer', 'hr-dept-001', 5, 20),
			('hr-job-002', 'HR Manager', 'hr-dept-002', 1, 3)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO hr_employees (id, name, job_id, department_id, work_email, work_phone)
		 VALUES
			('hr-emp-001', 'Alice Johnson', 'hr-job-001', 'hr-dept-001', 'alice@example.com', '+1-555-0101'),
			('hr-emp-002', 'Bob Smith', 'hr-job-002', 'hr-dept-002', 'bob@example.com', '+1-555-0102'),
			('hr-emp-003', 'Carol White', 'hr-job-001', 'hr-dept-001', 'carol@example.com', '+1-555-0103')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO hr_contracts (id, name, employee_id, state, date_start, wage)
		 VALUES
			('hr-contract-001', 'Contract Alice', 'hr-emp-001', 'open', '2024-01-01', 5000.00),
			('hr-contract-002', 'Contract Bob', 'hr-emp-002', 'open', '2024-03-15', 6500.00)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
