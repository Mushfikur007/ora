// Package views defines UI view definitions for the stock module.
package views

import "ora-erp/kernel"

// Register adds all stock view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Products ────────────────────────────────────────
		kernel.ViewDef{
			ID: "stock_products_list", Name: "Products List", Model: "stock_products",
			Module: "stock", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Name", Type: "char", Required: true, Sortable: true, Searchable: true},
				{Name: "sku", Label: "SKU", Type: "char", Sortable: true, Searchable: true},
				{Name: "product_type", Label: "Product Type", Type: "selection", Sortable: true},
				{Name: "categ_id", Label: "Category", Type: "char"},
				{Name: "list_price", Label: "Sales Price", Type: "decimal", Sortable: true},
				{Name: "standard_price", Label: "Cost", Type: "decimal", Sortable: true},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},
		kernel.ViewDef{
			ID: "stock_products_form", Name: "Products Form", Model: "stock_products",
			Module: "stock", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Name", Type: "char", Required: true},
				{Name: "sku", Label: "SKU", Type: "char"},
				{Name: "default_code", Label: "Internal Reference", Type: "char"},
				{Name: "barcode", Label: "Barcode", Type: "char"},
				{Name: "product_type", Label: "Product Type", Type: "selection"},
				{Name: "categ_id", Label: "Category", Type: "char"},
				{Name: "uom_id", Label: "Unit of Measure", Type: "char"},
				{Name: "list_price", Label: "Sales Price", Type: "decimal"},
				{Name: "standard_price", Label: "Cost", Type: "decimal"},
				{Name: "volume", Label: "Volume", Type: "decimal"},
				{Name: "weight", Label: "Weight", Type: "decimal"},
				{Name: "tracking", Label: "Tracking", Type: "selection"},
				{Name: "description", Label: "Description", Type: "text"},
				{Name: "sale_ok", Label: "Can be Sold", Type: "boolean"},
				{Name: "purchase_ok", Label: "Can be Purchased", Type: "boolean"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── Product Categories ──────────────────────────────
		kernel.ViewDef{
			ID: "stock_product_categories_list", Name: "Product Categories List", Model: "stock_product_categories",
			Module: "stock", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Name", Type: "char", Required: true, Sortable: true, Searchable: true},
				{Name: "parent_id", Label: "Parent Category", Type: "char"},
				{Name: "complete_name", Label: "Full Name", Type: "char"},
			}},
		},
		kernel.ViewDef{
			ID: "stock_product_categories_form", Name: "Product Categories Form", Model: "stock_product_categories",
			Module: "stock", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Name", Type: "char", Required: true},
				{Name: "parent_id", Label: "Parent Category", Type: "char"},
				{Name: "removal_strategy", Label: "Removal Strategy", Type: "selection"},
				{Name: "property_valuation", Label: "Inventory Valuation", Type: "selection"},
				{Name: "property_cost_method", Label: "Costing Method", Type: "selection"},
			}},
		},

		// ── Warehouses ──────────────────────────────────────
		kernel.ViewDef{
			ID: "stock_warehouses_list", Name: "Warehouses List", Model: "stock_warehouses",
			Module: "stock", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Warehouse", Type: "char", Required: true, Sortable: true, Searchable: true},
				{Name: "code", Label: "Short Name", Type: "char", Required: true},
				{Name: "partner_id", Label: "Address", Type: "char"},
			}},
		},
		kernel.ViewDef{
			ID: "stock_warehouses_form", Name: "Warehouses Form", Model: "stock_warehouses",
			Module: "stock", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Warehouse", Type: "char", Required: true},
				{Name: "code", Label: "Short Name", Type: "char", Required: true},
				{Name: "partner_id", Label: "Address", Type: "char"},
				{Name: "reception_steps", Label: "Incoming Shipments", Type: "selection"},
				{Name: "delivery_steps", Label: "Outgoing Shipments", Type: "selection"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── Locations ───────────────────────────────────────
		kernel.ViewDef{
			ID: "stock_locations_list", Name: "Locations List", Model: "stock_locations",
			Module: "stock", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Location", Type: "char", Required: true, Sortable: true, Searchable: true},
				{Name: "complete_name", Label: "Full Location Name", Type: "char", Sortable: true},
				{Name: "usage", Label: "Type", Type: "selection", Sortable: true},
				{Name: "location_type", Label: "Location Type", Type: "selection"},
			}},
		},
		kernel.ViewDef{
			ID: "stock_locations_form", Name: "Locations Form", Model: "stock_locations",
			Module: "stock", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Location", Type: "char", Required: true},
				{Name: "usage", Label: "Type", Type: "selection"},
				{Name: "parent_id", Label: "Parent Location", Type: "char"},
				{Name: "warehouse_id", Label: "Warehouse", Type: "char"},
				{Name: "scrap_location", Label: "Is a Scrap Location", Type: "boolean"},
				{Name: "return_location", Label: "Is a Return Location", Type: "boolean"},
				{Name: "barcode", Label: "Barcode", Type: "char"},
				{Name: "is_active", Label: "Active", Type: "boolean"},
			}},
		},

		// ── Pickings ────────────────────────────────────────
		kernel.ViewDef{
			ID: "stock_pickings_list", Name: "Transfers List", Model: "stock_pickings",
			Module: "stock", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Reference", Type: "char", Sortable: true, Searchable: true},
				{Name: "state", Label: "Status", Type: "selection", Sortable: true},
				{Name: "origin", Label: "Source Document", Type: "char", Searchable: true},
				{Name: "partner_id", Label: "Contact", Type: "char"},
				{Name: "picking_type_id", Label: "Operation Type", Type: "char"},
				{Name: "scheduled_date", Label: "Scheduled Date", Type: "datetime", Sortable: true},
			}},
		},
		kernel.ViewDef{
			ID: "stock_pickings_form", Name: "Transfers Form", Model: "stock_pickings",
			Module: "stock", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Reference", Type: "char"},
				{Name: "origin", Label: "Source Document", Type: "char"},
				{Name: "state", Label: "Status", Type: "selection"},
				{Name: "priority", Label: "Priority", Type: "selection"},
				{Name: "scheduled_date", Label: "Scheduled Date", Type: "datetime"},
				{Name: "picking_type_id", Label: "Operation Type", Type: "char"},
				{Name: "partner_id", Label: "Contact", Type: "char"},
				{Name: "location_id", Label: "Source Location", Type: "char", Required: true},
				{Name: "location_dest_id", Label: "Destination Location", Type: "char", Required: true},
				{Name: "note", Label: "Notes", Type: "text"},
			}},
		},

		// ── Quants ──────────────────────────────────────────
		kernel.ViewDef{
			ID: "stock_quants_list", Name: "Inventory List", Model: "stock_quants",
			Module: "stock", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "product_id", Label: "Product", Type: "char", Sortable: true, Searchable: true},
				{Name: "location_id", Label: "Location", Type: "char", Sortable: true},
				{Name: "lot_id", Label: "Lot/Serial Number", Type: "char"},
				{Name: "quantity", Label: "On Hand Quantity", Type: "decimal", Sortable: true},
				{Name: "reserved_quantity", Label: "Reserved Quantity", Type: "decimal"},
			}},
		},
		kernel.ViewDef{
			ID: "stock_quants_form", Name: "Inventory Form", Model: "stock_quants",
			Module: "stock", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "product_id", Label: "Product", Type: "char", Required: true},
				{Name: "location_id", Label: "Location", Type: "char", Required: true},
				{Name: "lot_id", Label: "Lot/Serial Number", Type: "char"},
				{Name: "quantity", Label: "On Hand Quantity", Type: "decimal"},
				{Name: "reserved_quantity", Label: "Reserved Quantity", Type: "decimal"},
				{Name: "inventory_quantity", Label: "Counted Quantity", Type: "decimal"},
			}},
		},

		// ── Lots ────────────────────────────────────────────
		kernel.ViewDef{
			ID: "stock_lots_list", Name: "Lots/Serial Numbers List", Model: "stock_lots",
			Module: "stock", Type: "list", Priority: 16,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Lot/Serial Number", Type: "char", Required: true, Sortable: true, Searchable: true},
				{Name: "product_id", Label: "Product", Type: "char", Sortable: true},
				{Name: "ref", Label: "Internal Reference", Type: "char"},
				{Name: "expiration_date", Label: "Expiration Date", Type: "datetime"},
			}},
		},
		kernel.ViewDef{
			ID: "stock_lots_form", Name: "Lots/Serial Numbers Form", Model: "stock_lots",
			Module: "stock", Type: "form", Priority: 20,
			Arch: kernel.ViewArch{Fields: []kernel.ViewField{
				{Name: "name", Label: "Lot/Serial Number", Type: "char", Required: true},
				{Name: "product_id", Label: "Product", Type: "char", Required: true},
				{Name: "ref", Label: "Internal Reference", Type: "char"},
				{Name: "expiration_date", Label: "Expiration Date", Type: "datetime"},
				{Name: "note", Label: "Description", Type: "text"},
			}},
		},
	)
}
