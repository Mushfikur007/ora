// Package models defines the database tables for the calendar module.
package models

import (
	"context"

	"ora-erp/kernel"
)

// CreateTables creates all calendar-related tables in CockroachDB.
func CreateTables(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`CREATE TABLE IF NOT EXISTS calendar_events (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			description     TEXT,
			user_id         STRING,
			partner_id      STRING,
			location        STRING,
			videocall_location STRING,
			videocall_source STRING DEFAULT 'discuss',
			videocall_channel_id STRING,
			start           TIMESTAMPTZ NOT NULL,
			stop            TIMESTAMPTZ NOT NULL,
			start_date      TIMESTAMPTZ,
			stop_date       TIMESTAMPTZ,
			allday          BOOL DEFAULT false,
			duration        DECIMAL(10,2) DEFAULT 1,
			recurrency      BOOL DEFAULT false,
			recurrence_id   STRING,
			follow_recurrence BOOL DEFAULT true,
			rrule           STRING,
			rrule_type      STRING DEFAULT 'daily',
			end_type        STRING DEFAULT 'count',
			interval_val    INT DEFAULT 1,
			count           INT DEFAULT 1,
			mon             BOOL DEFAULT false,
			tue             BOOL DEFAULT false,
			wed             BOOL DEFAULT false,
			thu             BOOL DEFAULT false,
			fri             BOOL DEFAULT false,
			sat             BOOL DEFAULT false,
			sun             BOOL DEFAULT false,
			month_by        STRING DEFAULT 'date',
			day             INT DEFAULT 1,
			weekday         STRING DEFAULT 'MON',
			byday           STRING DEFAULT '1',
			until           TIMESTAMPTZ,
			alarm_ids       JSONB DEFAULT '[]',
			partner_ids     JSONB DEFAULT '[]',
			attendee_ids    JSONB DEFAULT '[]',
			categ_ids       JSONB DEFAULT '[]',
			privacy         STRING DEFAULT 'public',
			show_as         STRING DEFAULT 'busy',
			res_model       STRING,
			res_id          STRING,
			res_model_id    STRING,
			activity_ids    JSONB DEFAULT '[]',
			is_highlighted  BOOL DEFAULT false,
			is_organizer_alone BOOL DEFAULT false,
			need_sync       BOOL DEFAULT false,
			ms_organizer_event_id STRING,
			ms_universal_event_id STRING,
			google_id       STRING,
			is_active       BOOL NOT NULL DEFAULT true,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS calendar_attendees (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			event_id        STRING NOT NULL,
			partner_id      STRING NOT NULL,
			common_name     STRING,
			email           STRING,
			phone           STRING,
			state           STRING DEFAULT 'needsAction',
			availability    STRING DEFAULT 'free',
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS calendar_alarms (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name            STRING NOT NULL,
			alarm_type      STRING NOT NULL DEFAULT 'notification',
			duration        INT DEFAULT 1,
			interval_val    STRING DEFAULT 'hours',
			duration_minutes INT DEFAULT 60,
			mail_template_id STRING,
			body            TEXT,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS calendar_recurrence (
			id              STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			event_id        STRING,
			rrule           STRING,
			rrule_type      STRING DEFAULT 'daily',
			end_type        STRING DEFAULT 'count',
			interval_val    INT DEFAULT 1,
			count           INT DEFAULT 1,
			mon             BOOL DEFAULT false,
			tue             BOOL DEFAULT false,
			wed             BOOL DEFAULT false,
			thu             BOOL DEFAULT false,
			fri             BOOL DEFAULT false,
			sat             BOOL DEFAULT false,
			sun             BOOL DEFAULT false,
			month_by        STRING DEFAULT 'date',
			day             INT DEFAULT 1,
			weekday         STRING DEFAULT 'MON',
			byday           STRING DEFAULT '1',
			until           TIMESTAMPTZ,
			dtstart         TIMESTAMPTZ,
			base_event_id   STRING,
			calendar_event_ids JSONB DEFAULT '[]',
			need_sync       BOOL DEFAULT false,
			ms_organizer_event_id STRING,
			ms_universal_event_id STRING,
			google_id       STRING,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS calendar_event_types (
			id          STRING PRIMARY KEY DEFAULT gen_random_uuid()::STRING,
			name        STRING NOT NULL,
			color       INT DEFAULT 0,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
