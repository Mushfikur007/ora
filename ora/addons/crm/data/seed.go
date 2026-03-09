// Package data provides seed data for the crm module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into crm tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO crm_stages (id, name, sequence, is_won, fold)
		 VALUES
			('crm-stage-001', 'New', 1, false, false),
			('crm-stage-002', 'Qualified', 2, false, false),
			('crm-stage-003', 'Proposition', 3, false, false),
			('crm-stage-004', 'Won', 4, true, true)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO crm_teams (id, name, user_id, color)
		 VALUES
			('crm-team-001', 'Sales Team', 'user-001', 1),
			('crm-team-002', 'Online Sales', 'user-002', 2)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO crm_leads (id, name, type, partner_id, user_id, team_id, stage_id, probability, expected_revenue)
		 VALUES
			('crm-lead-001', 'New ERP Implementation', 'opportunity', 'partner-001', 'user-001', 'crm-team-001', 'crm-stage-002', 60.00, 50000.00),
			('crm-lead-002', 'Website Inquiry', 'lead', NULL, 'user-002', 'crm-team-002', 'crm-stage-001', 10.00, 5000.00),
			('crm-lead-003', 'Renewal Contract', 'opportunity', 'partner-003', 'user-001', 'crm-team-001', 'crm-stage-003', 80.00, 25000.00)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO crm_lost_reasons (id, name)
		 VALUES
			('lost-001', 'Too expensive'),
			('lost-002', 'Chose competitor'),
			('lost-003', 'No budget')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO crm_tags (id, name, color)
		 VALUES
			('crm-tag-001', 'Enterprise', 1),
			('crm-tag-002', 'SMB', 2),
			('crm-tag-003', 'Referral', 3)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
