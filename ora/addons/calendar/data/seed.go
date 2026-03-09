// Package data provides seed data for the calendar module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into calendar tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO calendar_events (id, name, start, stop, allday, privacy)
		 VALUES
			('cal-evt-001', 'Team Standup', '2024-04-01 09:00:00+00', '2024-04-01 09:30:00+00', false, 'public'),
			('cal-evt-002', 'Sprint Planning', '2024-04-01 14:00:00+00', '2024-04-01 16:00:00+00', false, 'public'),
			('cal-evt-003', 'Company Holiday', '2024-04-05 00:00:00+00', '2024-04-05 23:59:59+00', true, 'public')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO calendar_alarms (id, name, alarm_type, duration, interval_val)
		 VALUES
			('cal-alm-001', '15 Minutes Before', 'notification', 15, 'minutes'),
			('cal-alm-002', '1 Hour Before', 'notification', 1, 'hours'),
			('cal-alm-003', 'Email 1 Day Before', 'email', 1, 'days')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO calendar_event_types (id, name, color)
		 VALUES
			('cal-type-001', 'Meeting', 1),
			('cal-type-002', 'Phone Call', 2),
			('cal-type-003', 'Out of Office', 3)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
