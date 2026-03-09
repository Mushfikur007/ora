// Package views defines UI view definitions for the mail module.
package views

import "ora-erp/kernel"

// Register adds all mail view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Messages ────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "mail_message_list",
			Name:     "Messages",
			Model:    "mail_messages",
			Module:   "mail",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "subject", Label: "Subject", Type: "char", Sortable: true, Searchable: true},
					{Name: "model", Label: "Model", Type: "char", Searchable: true},
					{Name: "res_id", Label: "Record", Type: "char"},
					{Name: "message_type", Label: "Type", Type: "selection", Sortable: true},
					{Name: "date", Label: "Date", Type: "datetime", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "mail_message_form",
			Name:     "Message",
			Model:    "mail_messages",
			Module:   "mail",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "subject", Label: "Subject", Type: "char"},
					{Name: "body", Label: "Body", Type: "text"},
					{Name: "message_type", Label: "Type", Type: "selection"},
					{Name: "model", Label: "Model", Type: "char"},
					{Name: "res_id", Label: "Record ID", Type: "char"},
					{Name: "author_id", Label: "Author", Type: "char"},
					{Name: "email_from", Label: "Email From", Type: "char"},
					{Name: "reply_to", Label: "Reply To", Type: "char"},
					{Name: "is_internal", Label: "Internal", Type: "boolean"},
				},
			},
		},

		// ── Channels ────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "mail_channel_list",
			Name:     "Channels",
			Model:    "mail_channels",
			Module:   "mail",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "channel_type", Label: "Type", Type: "selection", Sortable: true},
					{Name: "member_count", Label: "Members", Type: "integer", Sortable: true},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "mail_channel_form",
			Name:     "Channel",
			Model:    "mail_channels",
			Module:   "mail",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "channel_type", Label: "Type", Type: "selection"},
					{Name: "description", Label: "Description", Type: "text"},
					{Name: "group_public_id", Label: "Public Group", Type: "char"},
					{Name: "default_display_mode", Label: "Display Mode", Type: "selection"},
					{Name: "allow_public_upload", Label: "Public Upload", Type: "boolean"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},

		// ── Activities ──────────────────────────────────────────
		kernel.ViewDef{
			ID:       "mail_activity_list",
			Name:     "Activities",
			Model:    "mail_activities",
			Module:   "mail",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "res_model", Label: "Model", Type: "char", Searchable: true},
					{Name: "res_id", Label: "Record", Type: "char"},
					{Name: "activity_type_id", Label: "Type", Type: "char", Searchable: true},
					{Name: "summary", Label: "Summary", Type: "char", Searchable: true},
					{Name: "date_deadline", Label: "Deadline", Type: "datetime", Sortable: true},
					{Name: "user_id", Label: "Assigned To", Type: "char"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "mail_activity_form",
			Name:     "Activity",
			Model:    "mail_activities",
			Module:   "mail",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "res_model", Label: "Model", Type: "char", Required: true},
					{Name: "res_id", Label: "Record ID", Type: "char", Required: true},
					{Name: "activity_type_id", Label: "Activity Type", Type: "char", Required: true},
					{Name: "summary", Label: "Summary", Type: "char"},
					{Name: "note", Label: "Note", Type: "text"},
					{Name: "date_deadline", Label: "Deadline", Type: "datetime", Required: true},
					{Name: "user_id", Label: "Assigned To", Type: "char", Required: true},
					{Name: "chaining_type", Label: "Chaining", Type: "selection"},
				},
			},
		},

		// ── Activity Types ──────────────────────────────────────
		kernel.ViewDef{
			ID:       "mail_activity_type_list",
			Name:     "Activity Types",
			Model:    "mail_activity_types",
			Module:   "mail",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "category", Label: "Category", Type: "selection", Sortable: true},
					{Name: "delay_count", Label: "Delay", Type: "integer"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "mail_activity_type_form",
			Name:     "Activity Type",
			Model:    "mail_activity_types",
			Module:   "mail",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "category", Label: "Category", Type: "selection"},
					{Name: "delay_count", Label: "Delay Count", Type: "integer"},
					{Name: "delay_unit", Label: "Delay Unit", Type: "selection"},
					{Name: "icon", Label: "Icon", Type: "char"},
					{Name: "chaining_type", Label: "Chaining", Type: "selection"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},

		// ── Templates ───────────────────────────────────────────
		kernel.ViewDef{
			ID:       "mail_template_list",
			Name:     "Mail Templates",
			Model:    "mail_templates",
			Module:   "mail",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "subject", Label: "Subject", Type: "char", Searchable: true},
					{Name: "model_id", Label: "Model", Type: "char"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "mail_template_form",
			Name:     "Mail Template",
			Model:    "mail_templates",
			Module:   "mail",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "model_id", Label: "Model", Type: "char"},
					{Name: "subject", Label: "Subject", Type: "char"},
					{Name: "body_html", Label: "Body", Type: "text"},
					{Name: "email_from", Label: "From", Type: "char"},
					{Name: "email_to", Label: "To", Type: "char"},
					{Name: "email_cc", Label: "CC", Type: "char"},
					{Name: "reply_to", Label: "Reply To", Type: "char"},
					{Name: "auto_delete", Label: "Auto Delete", Type: "boolean"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},

		// ── Aliases ─────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "mail_alias_list",
			Name:     "Mail Aliases",
			Model:    "mail_aliases",
			Module:   "mail",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "alias_name", Label: "Alias", Type: "char", Sortable: true, Searchable: true},
					{Name: "alias_model_id", Label: "Model", Type: "char"},
					{Name: "alias_contact", Label: "Contact Security", Type: "selection"},
					{Name: "alias_status", Label: "Status", Type: "selection"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "mail_alias_form",
			Name:     "Mail Alias",
			Model:    "mail_aliases",
			Module:   "mail",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "alias_name", Label: "Alias", Type: "char"},
					{Name: "alias_model_id", Label: "Model", Type: "char", Required: true},
					{Name: "alias_user_id", Label: "Owner", Type: "char"},
					{Name: "alias_contact", Label: "Contact Security", Type: "selection"},
					{Name: "alias_incoming_local", Label: "Local Only", Type: "boolean"},
					{Name: "alias_status", Label: "Status", Type: "selection"},
				},
			},
		},
	)
}
