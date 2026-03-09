// Package data provides seed data for the project module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into project tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO project_task_stages (id, name, sequence, fold, is_closed)
		 VALUES
			('stage-001', 'New', 1, false, false),
			('stage-002', 'In Progress', 5, false, false),
			('stage-003', 'Done', 10, true, true),
			('stage-004', 'Cancelled', 15, true, true)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO project_projects (id, name, state, user_id, date_start)
		 VALUES
			('proj-001', 'Website Redesign', 'open', 'user-001', '2026-01-15'),
			('proj-002', 'Mobile App v2', 'open', 'user-002', '2026-02-01'),
			('proj-003', 'Data Migration', 'open', 'user-001', '2026-03-01')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO project_tasks (id, name, project_id, stage_id, state, priority, date_deadline)
		 VALUES
			('task-001', 'Design mockups', 'proj-001', 'stage-001', '01_in_progress', '1', '2026-03-20'),
			('task-002', 'Implement API', 'proj-002', 'stage-002', '01_in_progress', '0', '2026-04-01'),
			('task-003', 'Write tests', 'proj-002', 'stage-001', '01_in_progress', '0', '2026-04-10')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO project_milestones (id, name, project_id, deadline, is_reached)
		 VALUES
			('ms-001', 'Alpha Release', 'proj-002', '2026-04-15', false),
			('ms-002', 'Beta Release', 'proj-002', '2026-05-15', false)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO project_updates (id, name, project_id, status, date)
		 VALUES
			('upd-001', 'Week 10 Update', 'proj-001', 'on_track', '2026-03-09'),
			('upd-002', 'Week 10 Update', 'proj-002', 'at_risk', '2026-03-09')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO project_tags (id, name, color)
		 VALUES
			('tag-001', 'Urgent', 1),
			('tag-002', 'Backend', 2),
			('tag-003', 'Frontend', 3)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
