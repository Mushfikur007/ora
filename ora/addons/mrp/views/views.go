// Package views defines UI view definitions for the mrp module.
package views

import "ora-erp/kernel"

// Register adds all mrp view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Productions ─────────────────────────────────────
		kernel.ViewDef{
			ID: "mrp_productions_list", Name: "Manufacturing Orders List", Model: "mrp_productions",
			Module: "mrp", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Reference", Type: "char", Sortable: true, Searchable: true},
				{Name: "product_id", Label: "Product", Type: "char", Sortable: true, Searchable: true},
				{Name: "product_qty", Label: "Quantity", Type: "decimal", Sortable: true},
				{Name: "state", Label: "Status", Type: "selection", Sortable: true},
				{Name: "date_start", Label: "Start Date", Type: "datetime", Sortable: true},
				{Name: "date_finished", Label: "End Date", Type: "datetime", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "mrp_productions_form", Name: "Manufacturing Order Form", Model: "mrp_productions",
			Module: "mrp", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Reference", Type: "char"},
				{Name: "product_id", Label: "Product", Type: "char", Required: true},
				{Name: "product_qty", Label: "Quantity", Type: "decimal", Required: true},
				{Name: "bom_id", Label: "Bill of Material", Type: "char"},
				{Name: "state", Label: "Status", Type: "selection"},
				{Name: "priority", Label: "Priority", Type: "selection"},
				{Name: "date_start", Label: "Start Date", Type: "datetime"},
				{Name: "date_finished", Label: "End Date", Type: "datetime"},
				{Name: "date_deadline", Label: "Deadline", Type: "datetime"},
				{Name: "location_src_id", Label: "Components Location", Type: "char"},
				{Name: "location_dest_id", Label: "Finished Products Location", Type: "char"},
				{Name: "qty_produced", Label: "Quantity Produced", Type: "decimal", Readonly: true},
				{Name: "origin", Label: "Source", Type: "char"},
			}},
		},

		// ── BOMs ────────────────────────────────────────────
		kernel.ViewDef{
			ID: "mrp_boms_list", Name: "Bills of Materials List", Model: "mrp_boms",
			Module: "mrp", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "product_tmpl_id", Label: "Product", Type: "char", Sortable: true, Searchable: true},
				{Name: "code", Label: "Reference", Type: "char", Searchable: true},
				{Name: "bom_type", Label: "BoM Type", Type: "selection", Sortable: true},
				{Name: "product_qty", Label: "Quantity", Type: "decimal", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "mrp_boms_form", Name: "Bill of Material Form", Model: "mrp_boms",
			Module: "mrp", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "product_tmpl_id", Label: "Product", Type: "char", Required: true},
				{Name: "product_id", Label: "Product Variant", Type: "char"},
				{Name: "code", Label: "Reference", Type: "char"},
				{Name: "bom_type", Label: "BoM Type", Type: "selection"},
				{Name: "product_qty", Label: "Quantity", Type: "decimal", Required: true},
				{Name: "product_uom_id", Label: "Unit of Measure", Type: "char"},
				{Name: "ready_to_produce", Label: "Manufacturing Readiness", Type: "selection"},
				{Name: "consumption", Label: "Flexible Consumption", Type: "selection"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── BOM Lines ───────────────────────────────────────
		kernel.ViewDef{
			ID: "mrp_bom_lines_list", Name: "BoM Lines List", Model: "mrp_bom_lines",
			Module: "mrp", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "bom_id", Label: "Bill of Material", Type: "char"},
				{Name: "product_id", Label: "Component", Type: "char", Required: true, Searchable: true},
				{Name: "product_qty", Label: "Quantity", Type: "decimal", Required: true},
				{Name: "product_uom_id", Label: "Unit of Measure", Type: "char"},
			}},
		},
		kernel.ViewDef{
			ID: "mrp_bom_lines_form", Name: "BoM Line Form", Model: "mrp_bom_lines",
			Module: "mrp", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "bom_id", Label: "Bill of Material", Type: "char", Required: true},
				{Name: "product_id", Label: "Component", Type: "char", Required: true},
				{Name: "product_qty", Label: "Quantity", Type: "decimal", Required: true},
				{Name: "product_uom_id", Label: "Unit of Measure", Type: "char"},
				{Name: "sequence", Label: "Sequence", Type: "integer"},
				{Name: "operation_id", Label: "Consumed in Operation", Type: "char"},
				{Name: "manual_consumption", Label: "Manual Consumption", Type: "boolean"},
			}},
		},

		// ── Work Centers ────────────────────────────────────
		kernel.ViewDef{
			ID: "mrp_workcenters_list", Name: "Work Centers List", Model: "mrp_workcenters",
			Module: "mrp", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Work Center", Type: "char", Required: true, Sortable: true, Searchable: true},
				{Name: "code", Label: "Code", Type: "char", Searchable: true},
				{Name: "working_state", Label: "Status", Type: "selection", Sortable: true},
				{Name: "capacity", Label: "Capacity", Type: "decimal", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "mrp_workcenters_form", Name: "Work Center Form", Model: "mrp_workcenters",
			Module: "mrp", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Work Center", Type: "char", Required: true},
				{Name: "code", Label: "Code", Type: "char"},
				{Name: "working_state", Label: "Status", Type: "selection"},
				{Name: "capacity", Label: "Capacity", Type: "decimal"},
				{Name: "costs_hour", Label: "Cost per Hour", Type: "decimal"},
				{Name: "time_start", Label: "Startup Time", Type: "decimal"},
				{Name: "time_stop", Label: "Cleanup Time", Type: "decimal"},
				{Name: "time_efficiency", Label: "Time Efficiency (%)", Type: "decimal"},
				{Name: "oee_target", Label: "OEE Target (%)", Type: "decimal"},
				{Name: "note", Label: "Description", Type: "text"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── Work Orders ─────────────────────────────────────
		kernel.ViewDef{
			ID: "mrp_workorders_list", Name: "Work Orders List", Model: "mrp_workorders",
			Module: "mrp", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Work Order", Type: "char", Sortable: true, Searchable: true},
				{Name: "production_id", Label: "Manufacturing Order", Type: "char", Sortable: true},
				{Name: "workcenter_id", Label: "Work Center", Type: "char", Sortable: true},
				{Name: "state", Label: "Status", Type: "selection", Sortable: true},
				{Name: "duration", Label: "Real Duration", Type: "decimal", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "mrp_workorders_form", Name: "Work Order Form", Model: "mrp_workorders",
			Module: "mrp", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Work Order", Type: "char", Required: true},
				{Name: "production_id", Label: "Manufacturing Order", Type: "char", Required: true},
				{Name: "workcenter_id", Label: "Work Center", Type: "char", Required: true},
				{Name: "state", Label: "Status", Type: "selection"},
				{Name: "qty_producing", Label: "Currently Producing", Type: "decimal"},
				{Name: "qty_produced", Label: "Quantity Produced", Type: "decimal", Readonly: true},
				{Name: "qty_remaining", Label: "Quantity Remaining", Type: "decimal", Readonly: true},
				{Name: "duration", Label: "Real Duration", Type: "decimal", Readonly: true},
				{Name: "duration_expected", Label: "Expected Duration", Type: "decimal"},
				{Name: "date_start", Label: "Start Date", Type: "datetime"},
				{Name: "date_finished", Label: "End Date", Type: "datetime"},
			}},
		},

		// ── Routings ────────────────────────────────────────
		kernel.ViewDef{
			ID: "mrp_routings_list", Name: "Routings List", Model: "mrp_routings",
			Module: "mrp", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Operation", Type: "char", Required: true, Sortable: true, Searchable: true},
				{Name: "workcenter_id", Label: "Work Center", Type: "char", Sortable: true},
				{Name: "bom_id", Label: "Bill of Material", Type: "char"},
				{Name: "time_cycle", Label: "Duration (minutes)", Type: "decimal", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "mrp_routings_form", Name: "Routing Form", Model: "mrp_routings",
			Module: "mrp", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Operation", Type: "char", Required: true},
				{Name: "workcenter_id", Label: "Work Center", Type: "char", Required: true},
				{Name: "bom_id", Label: "Bill of Material", Type: "char"},
				{Name: "time_mode", Label: "Duration Computation", Type: "selection"},
				{Name: "time_cycle", Label: "Duration (minutes)", Type: "decimal"},
				{Name: "note", Label: "Description", Type: "text"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── Unbuild ─────────────────────────────────────────
		kernel.ViewDef{
			ID: "mrp_unbuild_list", Name: "Unbuild Orders List", Model: "mrp_unbuild",
			Module: "mrp", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Reference", Type: "char", Sortable: true},
				{Name: "product_id", Label: "Product", Type: "char", Sortable: true, Searchable: true},
				{Name: "product_qty", Label: "Quantity", Type: "decimal", Sortable: true},
				{Name: "mo_id", Label: "Manufacturing Order", Type: "char"},
				{Name: "state", Label: "Status", Type: "selection", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "mrp_unbuild_form", Name: "Unbuild Order Form", Model: "mrp_unbuild",
			Module: "mrp", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "product_id", Label: "Product", Type: "char", Required: true},
				{Name: "product_qty", Label: "Quantity", Type: "decimal", Required: true},
				{Name: "bom_id", Label: "Bill of Material", Type: "char"},
				{Name: "mo_id", Label: "Manufacturing Order", Type: "char"},
				{Name: "lot_id", Label: "Lot/Serial Number", Type: "char"},
				{Name: "location_id", Label: "Source Location", Type: "char"},
				{Name: "location_dest_id", Label: "Destination Location", Type: "char"},
				{Name: "state", Label: "Status", Type: "selection"},
			}},
		},
	)
}
