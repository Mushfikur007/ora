// Package security defines access rules for the stock module.
package security

import "ora-erp/kernel"

// Register adds all stock access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"stock_product_categories",
		"stock_products",
		"stock_warehouses",
		"stock_locations",
		"stock_picking_types",
		"stock_pickings",
		"stock_moves",
		"stock_move_lines",
		"stock_lots",
		"stock_quants",
		"stock_uom",
		"stock_scrap",
		"stock_rules",
		"stock_routes",
	}

	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID: "access_" + table + "_admin", Name: table + " admin access",
				Model: table, Module: "stock", Group: "admin",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: true,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_manager", Name: table + " manager access",
				Model: table, Module: "stock", Group: "manager",
				PermRead: true, PermWrite: true, PermCreate: true, PermUnlink: false,
			},
			kernel.AccessRule{
				ID: "access_" + table + "_user", Name: table + " user access",
				Model: table, Module: "stock", Group: "user",
				PermRead: true, PermWrite: false, PermCreate: false, PermUnlink: false,
			},
		)
	}
}
