// Package views defines UI view definitions for the lunch module.
package views

import "ora-erp/kernel"

// Register adds all lunch view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Lunch Orders ────────────────────────────────────────
		kernel.ViewDef{
			ID:       "lunch_order_list",
			Name:     "Lunch Orders",
			Model:    "lunch_orders",
			Module:   "lunch",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "user_id", Label: "Employee", Type: "char", Searchable: true},
					{Name: "product_id", Label: "Product", Type: "char", Searchable: true},
					{Name: "date", Label: "Date", Type: "datetime", Sortable: true},
					{Name: "price", Label: "Price", Type: "decimal", Sortable: true},
					{Name: "quantity", Label: "Quantity", Type: "integer"},
					{Name: "state", Label: "Status", Type: "selection", Sortable: true, Searchable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "lunch_order_form",
			Name:     "Lunch Order",
			Model:    "lunch_orders",
			Module:   "lunch",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "user_id", Label: "Employee", Type: "char", Required: true},
					{Name: "product_id", Label: "Product", Type: "char", Required: true},
					{Name: "date", Label: "Date", Type: "datetime"},
					{Name: "price", Label: "Price", Type: "decimal"},
					{Name: "quantity", Label: "Quantity", Type: "integer"},
					{Name: "state", Label: "Status", Type: "selection"},
					{Name: "note", Label: "Notes", Type: "text"},
					{Name: "lunch_location_id", Label: "Location", Type: "char"},
				},
			},
		},

		// ── Lunch Products ──────────────────────────────────────
		kernel.ViewDef{
			ID:       "lunch_product_list",
			Name:     "Lunch Products",
			Model:    "lunch_products",
			Module:   "lunch",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "category_id", Label: "Category", Type: "char", Searchable: true},
					{Name: "supplier_id", Label: "Supplier", Type: "char", Searchable: true},
					{Name: "price", Label: "Price", Type: "decimal", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "lunch_product_form",
			Name:     "Lunch Product",
			Model:    "lunch_products",
			Module:   "lunch",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "category_id", Label: "Category", Type: "char"},
					{Name: "supplier_id", Label: "Supplier", Type: "char"},
					{Name: "price", Label: "Price", Type: "decimal", Required: true},
					{Name: "description", Label: "Description", Type: "text"},
					{Name: "new_until", Label: "New Until", Type: "datetime"},
				},
			},
		},
	)
}
