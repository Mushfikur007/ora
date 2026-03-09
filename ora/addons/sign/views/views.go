// Package views defines UI view definitions for the sign module.
package views

import "ora-erp/kernel"

// Register adds all sign view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Sign Templates ──────────────────────────────────────
		kernel.ViewDef{
			ID:       "sign_template_list",
			Name:     "Sign Templates",
			Model:    "sign_templates",
			Module:   "sign",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "responsible_id", Label: "Responsible", Type: "char", Searchable: true},
					{Name: "num_pages", Label: "Pages", Type: "integer", Sortable: true},
					{Name: "privacy", Label: "Privacy", Type: "selection"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "sign_template_form",
			Name:     "Sign Template",
			Model:    "sign_templates",
			Module:   "sign",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "attachment_id", Label: "Attachment", Type: "char"},
					{Name: "responsible_id", Label: "Responsible", Type: "char"},
					{Name: "num_pages", Label: "Pages", Type: "integer"},
					{Name: "redirect_url", Label: "Redirect URL", Type: "char"},
					{Name: "privacy", Label: "Privacy", Type: "selection"},
				},
			},
		},

		// ── Sign Requests ───────────────────────────────────────
		kernel.ViewDef{
			ID:       "sign_request_list",
			Name:     "Sign Requests",
			Model:    "sign_requests",
			Module:   "sign",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "reference", Label: "Reference", Type: "char", Sortable: true, Searchable: true},
					{Name: "template_id", Label: "Template", Type: "char", Searchable: true},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true},
					{Name: "create_uid", Label: "Created By", Type: "char"},
					{Name: "signing_date", Label: "Signing Date", Type: "datetime", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "sign_request_form",
			Name:     "Sign Request",
			Model:    "sign_requests",
			Module:   "sign",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "template_id", Label: "Template", Type: "char", Required: true},
					{Name: "reference", Label: "Reference", Type: "char"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "subject", Label: "Subject", Type: "char"},
					{Name: "message", Label: "Message", Type: "text"},
					{Name: "validity", Label: "Validity", Type: "datetime"},
					{Name: "reminder", Label: "Reminder", Type: "integer"},
				},
			},
		},
	)
}
