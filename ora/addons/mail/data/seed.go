// Package data provides seed data for the mail module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into mail tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO mail_channels (id, name, channel_type, description)
		 VALUES
			('chan-001', 'General', 'channel', 'General discussion channel'),
			('chan-002', 'Sales Team', 'group', 'Sales team private group'),
			('chan-003', 'Support', 'channel', 'Customer support channel')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO mail_activity_types (id, name, category, delay_count, delay_unit)
		 VALUES
			('act-type-001', 'Email', 'default', 0, 'days'),
			('act-type-002', 'Call', 'phonecall', 2, 'days'),
			('act-type-003', 'Meeting', 'meeting', 5, 'days'),
			('act-type-004', 'To Do', 'default', 0, 'days')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO mail_templates (id, name, subject, model, body_html)
		 VALUES
			('tpl-001', 'Welcome Email', 'Welcome to ORA', 'res.partner', '<p>Welcome aboard!</p>'),
			('tpl-002', 'Password Reset', 'Reset your password', 'res.users', '<p>Click here to reset.</p>')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO mail_messages (id, subject, message_type, model, body)
		 VALUES
			('msg-001', 'Welcome', 'email', 'res.partner', 'Welcome to our platform'),
			('msg-002', 'Update', 'notification', 'sale.order', 'Your order has been confirmed')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO mail_aliases (id, alias_name, alias_model_id, alias_contact)
		 VALUES
			('alias-001', 'info', 'res.partner', 'everyone'),
			('alias-002', 'sales', 'crm.lead', 'employees')
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
