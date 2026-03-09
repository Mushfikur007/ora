// Package data provides seed data for the approvals module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records for the approvals module.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		// Approval Categories
		`INSERT INTO approval_categories (id, name, sequence, approval_type, approval_minimum) VALUES
			('acat-purchase', 'Purchase Request', 10, 'required', 1),
			('acat-expense', 'Expense Report', 20, 'required', 2),
			('acat-travel', 'Travel Request', 30, 'optional', 1)
		ON CONFLICT DO NOTHING`,

		// Approval Requests
		`INSERT INTO approval_requests (id, name, category_id, request_owner_id, request_status) VALUES
			('areq-001', 'New laptop purchase', 'acat-purchase', 'user-demo-1', 'new'),
			('areq-002', 'Q1 travel budget', 'acat-travel', 'user-demo-2', 'pending')
		ON CONFLICT DO NOTHING`,

		// Approval Approvers
		`INSERT INTO approval_approvers (id, request_id, user_id, status) VALUES
			('aappr-001', 'areq-001', 'user-demo-3', 'new'),
			('aappr-002', 'areq-002', 'user-demo-3', 'approved')
		ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
