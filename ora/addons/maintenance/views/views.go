// Package views defines UI view definitions for the maintenance module.
package views

import "ora-erp/kernel"

// Register adds all maintenance view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Equipment ───────────────────────────────────────
		kernel.ViewDef{
			ID: "maintenance_equipment_list", Name: "Equipment List", Model: "maintenance_equipment",
			Module: "maintenance", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Equipment", Type: "char", Sortable: true, Searchable: true},
				{Name: "category_id", Label: "Category", Type: "char", Sortable: true},
				{Name: "technician_user_id", Label: "Technician", Type: "char", Sortable: true},
				{Name: "owner_user_id", Label: "Owner", Type: "char", Sortable: true},
				{Name: "serial_no", Label: "Serial Number", Type: "char", Searchable: true},
			}},
		},
		kernel.ViewDef{
			ID: "maintenance_equipment_form", Name: "Equipment Form", Model: "maintenance_equipment",
			Module: "maintenance", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Equipment", Type: "char", Required: true},
				{Name: "category_id", Label: "Category", Type: "char"},
				{Name: "technician_user_id", Label: "Technician", Type: "char"},
				{Name: "owner_user_id", Label: "Owner", Type: "char"},
				{Name: "serial_no", Label: "Serial Number", Type: "char"},
				{Name: "model", Label: "Model", Type: "char"},
				{Name: "location", Label: "Location", Type: "char"},
				{Name: "cost", Label: "Cost", Type: "decimal"},
				{Name: "warranty_date", Label: "Warranty Date", Type: "date"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── Maintenance Requests ────────────────────────────
		kernel.ViewDef{
			ID: "maintenance_requests_list", Name: "Maintenance Requests List", Model: "maintenance_requests",
			Module: "maintenance", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Request", Type: "char", Sortable: true, Searchable: true},
				{Name: "equipment_id", Label: "Equipment", Type: "char", Sortable: true},
				{Name: "request_date", Label: "Request Date", Type: "date", Sortable: true},
				{Name: "stage_id", Label: "Stage", Type: "char", Sortable: true},
				{Name: "priority", Label: "Priority", Type: "selection", Sortable: true},
				{Name: "maintenance_type", Label: "Type", Type: "selection", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "maintenance_requests_form", Name: "Maintenance Request Form", Model: "maintenance_requests",
			Module: "maintenance", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Request", Type: "char", Required: true},
				{Name: "equipment_id", Label: "Equipment", Type: "char"},
				{Name: "request_date", Label: "Request Date", Type: "date"},
				{Name: "schedule_date", Label: "Scheduled Date", Type: "date"},
				{Name: "stage_id", Label: "Stage", Type: "char"},
				{Name: "priority", Label: "Priority", Type: "selection"},
				{Name: "maintenance_type", Label: "Type", Type: "selection"},
				{Name: "description", Label: "Description", Type: "text"},
				{Name: "duration", Label: "Duration (hours)", Type: "decimal"},
			}},
		},

		// ── Stages ──────────────────────────────────────────
		kernel.ViewDef{
			ID: "maintenance_stages_list", Name: "Maintenance Stages List", Model: "maintenance_stages",
			Module: "maintenance", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Stage", Type: "char", Sortable: true, Searchable: true},
				{Name: "sequence", Label: "Sequence", Type: "integer", Sortable: true},
				{Name: "done", Label: "Done", Type: "boolean"},
				{Name: "fold", Label: "Folded", Type: "boolean"},
			}},
		},
		kernel.ViewDef{
			ID: "maintenance_stages_form", Name: "Maintenance Stage Form", Model: "maintenance_stages",
			Module: "maintenance", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Stage", Type: "char", Required: true},
				{Name: "sequence", Label: "Sequence", Type: "integer"},
				{Name: "done", Label: "Done", Type: "boolean"},
				{Name: "fold", Label: "Folded", Type: "boolean"},
			}},
		},
	)
}
