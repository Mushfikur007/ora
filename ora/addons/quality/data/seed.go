// Package data provides seed data for the quality module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records for the quality module.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		// Alert Teams
		`INSERT INTO quality_alert_teams (id, name, color) VALUES
			('qteam-default', 'Default Quality Team', 1),
			('qteam-incoming', 'Incoming Inspection', 2)
		ON CONFLICT DO NOTHING`,

		// Alert Stages
		`INSERT INTO quality_alert_stages (id, name, sequence, done) VALUES
			('qstage-new', 'New', 1, false),
			('qstage-progress', 'In Progress', 5, false),
			('qstage-done', 'Done', 10, true)
		ON CONFLICT DO NOTHING`,

		// Quality Points
		`INSERT INTO quality_points (id, name, test_type, measure_on) VALUES
			('qp-passfail', 'Visual Inspection', 'passfail', 'move_line'),
			('qp-measure', 'Weight Check', 'measure', 'move_line')
		ON CONFLICT DO NOTHING`,

		// Quality Alerts
		`INSERT INTO quality_alerts (id, name, team_id, stage_id, priority) VALUES
			('qa-001', 'Defective batch #A12', 'qteam-default', 'qstage-new', '1'),
			('qa-002', 'Surface scratches on product', 'qteam-incoming', 'qstage-progress', '0')
		ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
