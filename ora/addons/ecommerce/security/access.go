// Package security defines access rules for the ecommerce module.
package security

import "ora-erp/kernel"

// Register adds all ecommerce access rules to the access registry.
func Register(ar *kernel.AccessRegistry) {
	tables := []string{
		"ecommerce_carts",
		"ecommerce_cart_lines",
		"payment_providers",
		"payment_transactions",
		"payment_tokens",
		"product_wishlist",
		"product_pricelists",
		"product_pricelist_items",
	}
	for _, table := range tables {
		ar.Register(
			kernel.AccessRule{
				ID:         "access_" + table + "_admin",
				Name:       table + " admin full access",
				Model:      table,
				Module:     "ecommerce",
				Group:      "admin",
				PermRead:   true,
				PermWrite:  true,
				PermCreate: true,
				PermUnlink: true,
			},
			kernel.AccessRule{
				ID:         "access_" + table + "_manager",
				Name:       table + " manager access",
				Model:      table,
				Module:     "ecommerce",
				Group:      "manager",
				PermRead:   true,
				PermWrite:  true,
				PermCreate: true,
				PermUnlink: false,
			},
			kernel.AccessRule{
				ID:         "access_" + table + "_user",
				Name:       table + " user read access",
				Model:      table,
				Module:     "ecommerce",
				Group:      "user",
				PermRead:   true,
				PermWrite:  false,
				PermCreate: false,
				PermUnlink: false,
			},
		)
	}
}
