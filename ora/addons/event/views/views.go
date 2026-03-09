// Package views defines UI view definitions for the event module.
package views

import "ora-erp/kernel"

// Register adds all event view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Events ──────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "event_list",
			Name:     "Events",
			Model:    "events",
			Module:   "event",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Event", Type: "char", Sortable: true, Searchable: true},
					{Name: "date_begin", Label: "Start Date", Type: "datetime", Sortable: true},
					{Name: "date_end", Label: "End Date", Type: "datetime", Sortable: true},
					{Name: "organizer_id", Label: "Organizer", Type: "char", Searchable: true},
					{Name: "stage_id", Label: "Stage", Type: "char"},
					{Name: "seats_max", Label: "Max Seats", Type: "integer"},
					{Name: "seats_available", Label: "Available", Type: "integer"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "event_form",
			Name:     "Event",
			Model:    "events",
			Module:   "event",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Event Name", Type: "char", Required: true},
					{Name: "date_begin", Label: "Start Date", Type: "datetime", Required: true},
					{Name: "date_end", Label: "End Date", Type: "datetime", Required: true},
					{Name: "date_tz", Label: "Timezone", Type: "selection"},
					{Name: "organizer_id", Label: "Organizer", Type: "char"},
					{Name: "responsible_id", Label: "Responsible", Type: "char"},
					{Name: "stage_id", Label: "Stage", Type: "char"},
					{Name: "event_type_id", Label: "Event Type", Type: "char"},
					{Name: "seats_limited", Label: "Limit Seats", Type: "boolean"},
					{Name: "seats_max", Label: "Max Seats", Type: "integer"},
					{Name: "auto_confirm", Label: "Auto Confirm", Type: "boolean"},
					{Name: "description", Label: "Description", Type: "text"},
					{Name: "note", Label: "Note", Type: "text"},
					{Name: "twitter_hashtag", Label: "Twitter Hashtag", Type: "char"},
				},
			},
		},

		// ── Event Registrations ─────────────────────────────────
		kernel.ViewDef{
			ID:       "event_registration_list",
			Name:     "Registrations",
			Model:    "event_registrations",
			Module:   "event",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "event_id", Label: "Event", Type: "char"},
					{Name: "name", Label: "Attendee Name", Type: "char", Searchable: true},
					{Name: "email", Label: "Email", Type: "char", Searchable: true},
					{Name: "phone", Label: "Phone", Type: "char"},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "event_registration_form",
			Name:     "Registration",
			Model:    "event_registrations",
			Module:   "event",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "event_id", Label: "Event", Type: "char", Required: true},
					{Name: "partner_id", Label: "Partner", Type: "char"},
					{Name: "name", Label: "Attendee Name", Type: "char"},
					{Name: "email", Label: "Email", Type: "char"},
					{Name: "phone", Label: "Phone", Type: "char"},
					{Name: "mobile", Label: "Mobile", Type: "char"},
					{Name: "event_ticket_id", Label: "Ticket", Type: "char"},
					{Name: "state", Label: "Status", Type: "selection"},
				},
			},
		},

		// ── Event Tracks ────────────────────────────────────────
		kernel.ViewDef{
			ID:       "event_track_list",
			Name:     "Tracks",
			Model:    "event_tracks",
			Module:   "event",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Track", Type: "char", Sortable: true, Searchable: true},
					{Name: "event_id", Label: "Event", Type: "char"},
					{Name: "partner_id", Label: "Speaker", Type: "char"},
					{Name: "stage_id", Label: "Stage", Type: "char"},
					{Name: "date", Label: "Date", Type: "datetime", Sortable: true},
					{Name: "duration", Label: "Duration", Type: "decimal"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "event_track_form",
			Name:     "Track",
			Model:    "event_tracks",
			Module:   "event",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Title", Type: "char", Required: true},
					{Name: "event_id", Label: "Event", Type: "char", Required: true},
					{Name: "partner_id", Label: "Speaker", Type: "char"},
					{Name: "partner_name", Label: "Speaker Name", Type: "char"},
					{Name: "partner_email", Label: "Speaker Email", Type: "char"},
					{Name: "stage_id", Label: "Stage", Type: "char"},
					{Name: "date", Label: "Date", Type: "datetime"},
					{Name: "duration", Label: "Duration (hours)", Type: "decimal"},
					{Name: "location_id", Label: "Location", Type: "char"},
					{Name: "description", Label: "Description", Type: "text"},
				},
			},
		},
	)
}
