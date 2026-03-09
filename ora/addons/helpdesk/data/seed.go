// Package data provides seed data for the helpdesk module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records for the helpdesk module.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		// Teams
		`INSERT INTO helpdesk_teams (id, name, use_sla, use_rating, color) VALUES
			('team-support', 'Customer Support', true, true, 1),
			('team-tech', 'Technical Support', true, false, 2)
		ON CONFLICT DO NOTHING`,

		// Stages
		`INSERT INTO helpdesk_stages (id, name, sequence, is_close, fold) VALUES
			('hstage-new', 'New', 1, false, false),
			('hstage-progress', 'In Progress', 5, false, false),
			('hstage-solved', 'Solved', 10, true, true)
		ON CONFLICT DO NOTHING`,

		// Ticket Types
		`INSERT INTO helpdesk_ticket_types (id, name) VALUES
			('ttype-question', 'Question'),
			('ttype-issue', 'Issue'),
			('ttype-request', 'Feature Request')
		ON CONFLICT DO NOTHING`,

		// Tickets
		`INSERT INTO helpdesk_tickets (id, name, team_id, stage_id, priority, kanban_state) VALUES
			('ticket-001', 'Cannot login to portal', 'team-support', 'hstage-new', '1', 'normal'),
			('ticket-002', 'Invoice PDF not generated', 'team-tech', 'hstage-progress', '2', 'blocked')
		ON CONFLICT DO NOTHING`,

		// SLA Policies
		`INSERT INTO helpdesk_sla (id, name, team_id, stage_id, priority, time_days, time_hours) VALUES
			('sla-urgent', 'Urgent Response', 'team-support', 'hstage-progress', '2', 0, 4),
			('sla-normal', 'Normal Response', 'team-support', 'hstage-progress', '0', 1, 0)
		ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
