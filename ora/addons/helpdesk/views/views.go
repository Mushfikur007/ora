// Package views defines UI view definitions for the helpdesk module.
package views

import "ora-erp/kernel"

// Register adds all helpdesk view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Tickets ─────────────────────────────────────────
		kernel.ViewDef{
			ID: "helpdesk_tickets_list", Name: "Helpdesk Tickets List", Model: "helpdesk_tickets",
			Module: "helpdesk", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Subject", Type: "char", Sortable: true, Searchable: true},
				{Name: "team_id", Label: "Team", Type: "char", Sortable: true},
				{Name: "user_id", Label: "Assigned To", Type: "char", Sortable: true},
				{Name: "partner_id", Label: "Customer", Type: "char", Sortable: true},
				{Name: "stage_id", Label: "Stage", Type: "char", Sortable: true},
				{Name: "priority", Label: "Priority", Type: "selection", Sortable: true},
				{Name: "kanban_state", Label: "Kanban State", Type: "selection", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "helpdesk_tickets_form", Name: "Helpdesk Ticket Form", Model: "helpdesk_tickets",
			Module: "helpdesk", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Subject", Type: "char", Required: true},
				{Name: "team_id", Label: "Team", Type: "char"},
				{Name: "user_id", Label: "Assigned To", Type: "char"},
				{Name: "partner_id", Label: "Customer", Type: "char"},
				{Name: "partner_email", Label: "Customer Email", Type: "char"},
				{Name: "stage_id", Label: "Stage", Type: "char"},
				{Name: "ticket_type_id", Label: "Ticket Type", Type: "char"},
				{Name: "priority", Label: "Priority", Type: "selection"},
				{Name: "kanban_state", Label: "Kanban State", Type: "selection"},
				{Name: "description", Label: "Description", Type: "text"},
				{Name: "sla_deadline", Label: "SLA Deadline", Type: "datetime", Readonly: true},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── Teams ───────────────────────────────────────────
		kernel.ViewDef{
			ID: "helpdesk_teams_list", Name: "Helpdesk Teams List", Model: "helpdesk_teams",
			Module: "helpdesk", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Team", Type: "char", Sortable: true, Searchable: true},
				{Name: "use_sla", Label: "SLA Policies", Type: "boolean"},
				{Name: "use_rating", Label: "Ratings", Type: "boolean"},
				{Name: "color", Label: "Color", Type: "integer"},
			}},
		},
		kernel.ViewDef{
			ID: "helpdesk_teams_form", Name: "Helpdesk Team Form", Model: "helpdesk_teams",
			Module: "helpdesk", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Team", Type: "char", Required: true},
				{Name: "description", Label: "Description", Type: "text"},
				{Name: "use_sla", Label: "SLA Policies", Type: "boolean"},
				{Name: "use_rating", Label: "Customer Ratings", Type: "boolean"},
				{Name: "assign_method", Label: "Assignment Method", Type: "selection"},
				{Name: "auto_close_ticket", Label: "Auto-Close Tickets", Type: "boolean"},
				{Name: "auto_close_day", Label: "Auto-Close After (days)", Type: "integer"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── Stages ──────────────────────────────────────────
		kernel.ViewDef{
			ID: "helpdesk_stages_list", Name: "Helpdesk Stages List", Model: "helpdesk_stages",
			Module: "helpdesk", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Stage", Type: "char", Sortable: true, Searchable: true},
				{Name: "sequence", Label: "Sequence", Type: "integer", Sortable: true},
				{Name: "fold", Label: "Folded", Type: "boolean"},
				{Name: "is_close", Label: "Closing Stage", Type: "boolean"},
			}},
		},
		kernel.ViewDef{
			ID: "helpdesk_stages_form", Name: "Helpdesk Stage Form", Model: "helpdesk_stages",
			Module: "helpdesk", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Stage", Type: "char", Required: true},
				{Name: "sequence", Label: "Sequence", Type: "integer"},
				{Name: "fold", Label: "Folded in Kanban", Type: "boolean"},
				{Name: "is_close", Label: "Closing Stage", Type: "boolean"},
			}},
		},

		// ── SLA Policies ────────────────────────────────────
		kernel.ViewDef{
			ID: "helpdesk_sla_list", Name: "SLA Policies List", Model: "helpdesk_sla",
			Module: "helpdesk", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "SLA Policy", Type: "char", Sortable: true, Searchable: true},
				{Name: "team_id", Label: "Team", Type: "char", Sortable: true},
				{Name: "stage_id", Label: "Target Stage", Type: "char", Sortable: true},
				{Name: "priority", Label: "Priority", Type: "selection", Sortable: true},
				{Name: "time_days", Label: "Days", Type: "integer", Sortable: true},
				{Name: "time_hours", Label: "Hours", Type: "integer", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "helpdesk_sla_form", Name: "SLA Policy Form", Model: "helpdesk_sla",
			Module: "helpdesk", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "SLA Policy", Type: "char", Required: true},
				{Name: "team_id", Label: "Team", Type: "char", Required: true},
				{Name: "stage_id", Label: "Target Stage", Type: "char", Required: true},
				{Name: "priority", Label: "Minimum Priority", Type: "selection"},
				{Name: "time_days", Label: "Days", Type: "integer"},
				{Name: "time_hours", Label: "Hours", Type: "integer"},
				{Name: "time_minutes", Label: "Minutes", Type: "integer"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},
	)
}
