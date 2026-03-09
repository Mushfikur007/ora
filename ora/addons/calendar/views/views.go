// Package views defines UI view definitions for the calendar module.
package views

import "ora-erp/kernel"

// Register adds all calendar view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Calendar Events ─────────────────────────────────────
		kernel.ViewDef{
			ID:       "calendar_event_list",
			Name:     "Calendar Events",
			Model:    "calendar_events",
			Module:   "calendar",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Summary", Type: "char", Sortable: true, Searchable: true},
					{Name: "start", Label: "Start", Type: "datetime", Sortable: true},
					{Name: "stop", Label: "End", Type: "datetime", Sortable: true},
					{Name: "allday", Label: "All Day", Type: "boolean"},
					{Name: "user_id", Label: "Organizer", Type: "char", Searchable: true},
					{Name: "location", Label: "Location", Type: "char"},
					{Name: "privacy", Label: "Privacy", Type: "selection"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "calendar_event_form",
			Name:     "Calendar Event",
			Model:    "calendar_events",
			Module:   "calendar",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Summary", Type: "char", Required: true},
					{Name: "start", Label: "Start", Type: "datetime", Required: true},
					{Name: "stop", Label: "End", Type: "datetime", Required: true},
					{Name: "allday", Label: "All Day", Type: "boolean"},
					{Name: "duration", Label: "Duration", Type: "decimal"},
					{Name: "user_id", Label: "Organizer", Type: "char"},
					{Name: "partner_ids", Label: "Attendees", Type: "jsonb"},
					{Name: "location", Label: "Location", Type: "char"},
					{Name: "description", Label: "Description", Type: "text"},
					{Name: "privacy", Label: "Privacy", Type: "selection"},
					{Name: "show_as", Label: "Show As", Type: "selection"},
					{Name: "recurrency", Label: "Recurrent", Type: "boolean"},
				},
			},
		},

		// ── Calendar Attendees ──────────────────────────────────
		kernel.ViewDef{
			ID:       "calendar_attendee_list",
			Name:     "Attendees",
			Model:    "calendar_attendees",
			Module:   "calendar",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "event_id", Label: "Event", Type: "char"},
					{Name: "partner_id", Label: "Partner", Type: "char"},
					{Name: "common_name", Label: "Name", Type: "char"},
					{Name: "email", Label: "Email", Type: "char"},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "calendar_attendee_form",
			Name:     "Attendee",
			Model:    "calendar_attendees",
			Module:   "calendar",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "event_id", Label: "Event", Type: "char", Required: true},
					{Name: "partner_id", Label: "Partner", Type: "char", Required: true},
					{Name: "common_name", Label: "Name", Type: "char"},
					{Name: "email", Label: "Email", Type: "char"},
					{Name: "phone", Label: "Phone", Type: "char"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "availability", Label: "Availability", Type: "selection"},
				},
			},
		},

		// ── Calendar Alarms ─────────────────────────────────────
		kernel.ViewDef{
			ID:       "calendar_alarm_list",
			Name:     "Reminders",
			Model:    "calendar_alarms",
			Module:   "calendar",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true},
					{Name: "alarm_type", Label: "Type", Type: "selection"},
					{Name: "duration", Label: "Duration", Type: "integer"},
					{Name: "interval_val", Label: "Interval", Type: "selection"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "calendar_alarm_form",
			Name:     "Reminder",
			Model:    "calendar_alarms",
			Module:   "calendar",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "alarm_type", Label: "Type", Type: "selection", Required: true},
					{Name: "duration", Label: "Duration", Type: "integer"},
					{Name: "interval_val", Label: "Interval", Type: "selection"},
					{Name: "duration_minutes", Label: "Minutes", Type: "integer", Readonly: true},
					{Name: "body", Label: "Body", Type: "text"},
				},
			},
		},
	)
}
