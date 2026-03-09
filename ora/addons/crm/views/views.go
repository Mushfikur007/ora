// Package views defines UI view definitions for the crm module.
package views

import "ora-erp/kernel"

// Register adds all crm view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Leads / Opportunities ───────────────────────────────
		kernel.ViewDef{
			ID:       "crm_lead_list",
			Name:     "Leads",
			Model:    "crm_leads",
			Module:   "crm",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "partner_id", Label: "Customer", Type: "char", Searchable: true},
					{Name: "user_id", Label: "Salesperson", Type: "char", Searchable: true},
					{Name: "team_id", Label: "Sales Team", Type: "char", Searchable: true},
					{Name: "stage_id", Label: "Stage", Type: "char", Searchable: true},
					{Name: "type", Label: "Type", Type: "selection", Sortable: true},
					{Name: "probability", Label: "Probability", Type: "decimal", Sortable: true},
					{Name: "expected_revenue", Label: "Expected Revenue", Type: "decimal", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "crm_lead_form",
			Name:     "Lead",
			Model:    "crm_leads",
			Module:   "crm",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "partner_id", Label: "Customer", Type: "char"},
					{Name: "partner_name", Label: "Company Name", Type: "char"},
					{Name: "contact_name", Label: "Contact Name", Type: "char"},
					{Name: "email_from", Label: "Email", Type: "char"},
					{Name: "phone", Label: "Phone", Type: "char"},
					{Name: "mobile", Label: "Mobile", Type: "char"},
					{Name: "user_id", Label: "Salesperson", Type: "char"},
					{Name: "team_id", Label: "Sales Team", Type: "char"},
					{Name: "stage_id", Label: "Stage", Type: "char"},
					{Name: "type", Label: "Type", Type: "selection", Required: true},
					{Name: "priority", Label: "Priority", Type: "selection"},
					{Name: "probability", Label: "Probability (%)", Type: "decimal"},
					{Name: "expected_revenue", Label: "Expected Revenue", Type: "decimal"},
					{Name: "date_deadline", Label: "Expected Closing", Type: "date"},
					{Name: "description", Label: "Notes", Type: "text"},
					{Name: "city", Label: "City", Type: "char"},
					{Name: "country_id", Label: "Country", Type: "char"},
					{Name: "lost_reason_id", Label: "Lost Reason", Type: "char"},
				},
			},
		},

		// ── Stages ──────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "crm_stage_list",
			Name:     "CRM Stages",
			Model:    "crm_stages",
			Module:   "crm",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Searchable: true},
					{Name: "sequence", Label: "Sequence", Type: "integer", Sortable: true},
					{Name: "is_won", Label: "Won Stage", Type: "boolean"},
					{Name: "fold", Label: "Folded", Type: "boolean"},
				},
			},
		},

		// ── Teams ───────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "crm_team_list",
			Name:     "Sales Teams",
			Model:    "crm_teams",
			Module:   "crm",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Searchable: true},
					{Name: "user_id", Label: "Team Leader", Type: "char"},
					{Name: "color", Label: "Color", Type: "integer"},
				},
			},
		},
	)
}
