// Package data provides seed data for the event module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into event tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO event_stages (id, name, sequence, pipe_status)
		 VALUES
			('evt-stage-001', 'New', 1, 'open'),
			('evt-stage-002', 'Confirmed', 2, 'open'),
			('evt-stage-003', 'Done', 3, 'open')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO events (id, name, date_begin, date_end, stage_id)
		 VALUES
			('evt-001', 'Annual Tech Conference', '2024-06-15 09:00:00+00', '2024-06-17 18:00:00+00', 'evt-stage-001'),
			('evt-002', 'Product Launch Webinar', '2024-07-01 14:00:00+00', '2024-07-01 16:00:00+00', 'evt-stage-001'),
			('evt-003', 'Team Building Workshop', '2024-08-10 10:00:00+00', '2024-08-10 17:00:00+00', 'evt-stage-002')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO event_registrations (id, event_id, name, email, state)
		 VALUES
			('evt-reg-001', 'evt-001', 'Alice Johnson', 'alice@example.com', 'open'),
			('evt-reg-002', 'evt-001', 'Bob Williams', 'bob@example.com', 'draft'),
			('evt-reg-003', 'evt-002', 'Carol Davis', 'carol@example.com', 'done')
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
