// Package data provides seed data for the recruitment module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into recruitment tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO hr_recruitment_stages (id, name, sequence, hired_stage)
		 VALUES
			('stage-001', 'New', 1, false),
			('stage-002', 'Initial Qualification', 2, false),
			('stage-003', 'Hired', 10, true)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO hr_applicants (id, partner_name, email_from, job_id, stage_id, priority)
		 VALUES
			('app-001', 'John Doe', 'john.doe@example.com', 'hr-job-001', 'stage-001', '1'),
			('app-002', 'Jane Roe', 'jane.roe@example.com', 'hr-job-001', 'stage-002', '2')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO hr_recruitment_degrees (id, name, sequence)
		 VALUES
			('deg-001', 'Bachelor', 1),
			('deg-002', 'Master', 2),
			('deg-003', 'PhD', 3)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
