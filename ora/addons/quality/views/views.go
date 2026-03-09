// Package views defines UI view definitions for the quality module.
package views

import "ora-erp/kernel"

// Register adds all quality view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Quality Points ──────────────────────────────────
		kernel.ViewDef{
			ID: "quality_points_list", Name: "Quality Points List", Model: "quality_points",
			Module: "quality", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Quality Point", Type: "char", Sortable: true, Searchable: true},
				{Name: "test_type", Label: "Test Type", Type: "selection", Sortable: true},
				{Name: "measure_on", Label: "Measure On", Type: "selection", Sortable: true},
				{Name: "sequence", Label: "Sequence", Type: "integer", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "quality_points_form", Name: "Quality Point Form", Model: "quality_points",
			Module: "quality", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Quality Point", Type: "char", Required: true},
				{Name: "test_type", Label: "Test Type", Type: "selection"},
				{Name: "measure_on", Label: "Measure On", Type: "selection"},
				{Name: "norm", Label: "Norm", Type: "decimal"},
				{Name: "tolerance_min", Label: "Tolerance Min", Type: "decimal"},
				{Name: "tolerance_max", Label: "Tolerance Max", Type: "decimal"},
				{Name: "note", Label: "Note", Type: "text"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── Quality Checks ──────────────────────────────────
		kernel.ViewDef{
			ID: "quality_checks_list", Name: "Quality Checks List", Model: "quality_checks",
			Module: "quality", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Check", Type: "char", Sortable: true, Searchable: true},
				{Name: "point_id", Label: "Quality Point", Type: "char", Sortable: true},
				{Name: "product_id", Label: "Product", Type: "char", Sortable: true},
				{Name: "quality_state", Label: "Status", Type: "selection", Sortable: true},
				{Name: "control_date", Label: "Control Date", Type: "datetime", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "quality_checks_form", Name: "Quality Check Form", Model: "quality_checks",
			Module: "quality", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Check", Type: "char"},
				{Name: "point_id", Label: "Quality Point", Type: "char"},
				{Name: "product_id", Label: "Product", Type: "char"},
				{Name: "quality_state", Label: "Status", Type: "selection"},
				{Name: "test_type", Label: "Test Type", Type: "selection"},
				{Name: "measure", Label: "Measure", Type: "decimal"},
				{Name: "norm", Label: "Norm", Type: "decimal"},
				{Name: "tolerance_min", Label: "Tolerance Min", Type: "decimal"},
				{Name: "tolerance_max", Label: "Tolerance Max", Type: "decimal"},
				{Name: "note", Label: "Note", Type: "text"},
			}},
		},

		// ── Quality Alerts ──────────────────────────────────
		kernel.ViewDef{
			ID: "quality_alerts_list", Name: "Quality Alerts List", Model: "quality_alerts",
			Module: "quality", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Alert", Type: "char", Sortable: true, Searchable: true},
				{Name: "product_tmpl_id", Label: "Product", Type: "char", Sortable: true},
				{Name: "team_id", Label: "Team", Type: "char", Sortable: true},
				{Name: "stage_id", Label: "Stage", Type: "char", Sortable: true},
				{Name: "priority", Label: "Priority", Type: "selection", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "quality_alerts_form", Name: "Quality Alert Form", Model: "quality_alerts",
			Module: "quality", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Alert", Type: "char", Required: true},
				{Name: "product_tmpl_id", Label: "Product Template", Type: "char"},
				{Name: "product_id", Label: "Product Variant", Type: "char"},
				{Name: "team_id", Label: "Team", Type: "char"},
				{Name: "stage_id", Label: "Stage", Type: "char"},
				{Name: "priority", Label: "Priority", Type: "selection"},
				{Name: "description", Label: "Description", Type: "text"},
				{Name: "action_corrective", Label: "Corrective Action", Type: "text"},
				{Name: "action_preventive", Label: "Preventive Action", Type: "text"},
			}},
		},
	)
}
