// Package views defines UI view definitions for the ecommerce module.
package views

import "ora-erp/kernel"

// Register adds all ecommerce view definitions to the view registry.
func Register(vr *kernel.ViewRegistry) {
	vr.Register(
		// ── Carts ───────────────────────────────────────────────
		kernel.ViewDef{
			ID:       "ecommerce_cart_list",
			Name:     "Carts",
			Model:    "ecommerce_carts",
			Module:   "ecommerce",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "partner_id", Label: "Customer", Type: "char", Searchable: true},
					{Name: "website_id", Label: "Website", Type: "char"},
					{Name: "state", Label: "State", Type: "selection", Sortable: true, Searchable: true},
					{Name: "amount_total", Label: "Total", Type: "decimal", Sortable: true},
					{Name: "date_order", Label: "Date", Type: "datetime", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "ecommerce_cart_form",
			Name:     "Cart",
			Model:    "ecommerce_carts",
			Module:   "ecommerce",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "partner_id", Label: "Customer", Type: "char"},
					{Name: "website_id", Label: "Website", Type: "char"},
					{Name: "state", Label: "State", Type: "selection"},
					{Name: "pricelist_id", Label: "Pricelist", Type: "char"},
					{Name: "currency_id", Label: "Currency", Type: "char"},
					{Name: "amount_untaxed", Label: "Untaxed", Type: "decimal", Readonly: true},
					{Name: "amount_tax", Label: "Tax", Type: "decimal", Readonly: true},
					{Name: "amount_total", Label: "Total", Type: "decimal", Readonly: true},
					{Name: "note", Label: "Note", Type: "text"},
				},
			},
		},

		// ── Cart Lines ──────────────────────────────────────────
		kernel.ViewDef{
			ID:       "ecommerce_cart_line_list",
			Name:     "Cart Lines",
			Model:    "ecommerce_cart_lines",
			Module:   "ecommerce",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "cart_id", Label: "Cart", Type: "char"},
					{Name: "product_id", Label: "Product", Type: "char", Searchable: true},
					{Name: "qty", Label: "Quantity", Type: "decimal"},
					{Name: "price_unit", Label: "Unit Price", Type: "decimal"},
					{Name: "price_total", Label: "Total", Type: "decimal", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "ecommerce_cart_line_form",
			Name:     "Cart Line",
			Model:    "ecommerce_cart_lines",
			Module:   "ecommerce",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "cart_id", Label: "Cart", Type: "char", Required: true},
					{Name: "product_id", Label: "Product", Type: "char", Required: true},
					{Name: "qty", Label: "Quantity", Type: "decimal", Required: true},
					{Name: "price_unit", Label: "Unit Price", Type: "decimal"},
					{Name: "discount", Label: "Discount %", Type: "decimal"},
					{Name: "price_subtotal", Label: "Subtotal", Type: "decimal", Readonly: true},
					{Name: "price_total", Label: "Total", Type: "decimal", Readonly: true},
				},
			},
		},

		// ── Payment Transactions ────────────────────────────────
		kernel.ViewDef{
			ID:       "payment_transaction_list",
			Name:     "Payment Transactions",
			Model:    "payment_transactions",
			Module:   "ecommerce",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "reference", Label: "Reference", Type: "char", Sortable: true, Searchable: true},
					{Name: "partner_id", Label: "Customer", Type: "char", Searchable: true},
					{Name: "amount", Label: "Amount", Type: "decimal", Sortable: true},
					{Name: "currency_id", Label: "Currency", Type: "char"},
					{Name: "state", Label: "State", Type: "selection", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "payment_transaction_form",
			Name:     "Payment Transaction",
			Model:    "payment_transactions",
			Module:   "ecommerce",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "reference", Label: "Reference", Type: "char", Required: true},
					{Name: "provider_id", Label: "Provider", Type: "char", Required: true},
					{Name: "partner_id", Label: "Customer", Type: "char", Required: true},
					{Name: "amount", Label: "Amount", Type: "decimal", Required: true},
					{Name: "currency_id", Label: "Currency", Type: "char", Required: true},
					{Name: "state", Label: "State", Type: "selection"},
					{Name: "operation", Label: "Operation", Type: "selection"},
					{Name: "fees", Label: "Fees", Type: "decimal"},
				},
			},
		},

		// ── Payment Providers ───────────────────────────────────
		kernel.ViewDef{
			ID:       "payment_provider_list",
			Name:     "Payment Providers",
			Model:    "payment_providers",
			Module:   "ecommerce",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "code", Label: "Code", Type: "char", Searchable: true},
					{Name: "state", Label: "State", Type: "selection", Sortable: true},
					{Name: "is_published", Label: "Published", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "payment_provider_form",
			Name:     "Payment Provider",
			Model:    "payment_providers",
			Module:   "ecommerce",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "code", Label: "Code", Type: "char", Required: true},
					{Name: "state", Label: "State", Type: "selection"},
					{Name: "company_id", Label: "Company", Type: "char"},
					{Name: "is_published", Label: "Published", Type: "boolean"},
					{Name: "allow_tokenization", Label: "Tokenization", Type: "boolean"},
					{Name: "capture_manually", Label: "Manual Capture", Type: "boolean"},
					{Name: "maximum_amount", Label: "Maximum Amount", Type: "decimal"},
				},
			},
		},

		// ── Wishlists ───────────────────────────────────────────
		kernel.ViewDef{
			ID:       "product_wishlist_list",
			Name:     "Wishlists",
			Model:    "product_wishlist",
			Module:   "ecommerce",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "partner_id", Label: "Customer", Type: "char", Searchable: true},
					{Name: "product_id", Label: "Product", Type: "char", Searchable: true},
					{Name: "website_id", Label: "Website", Type: "char"},
					{Name: "price", Label: "Price", Type: "decimal", Sortable: true},
				},
			},
		},
		kernel.ViewDef{
			ID:       "product_wishlist_form",
			Name:     "Wishlist Item",
			Model:    "product_wishlist",
			Module:   "ecommerce",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "partner_id", Label: "Customer", Type: "char"},
					{Name: "product_id", Label: "Product", Type: "char", Required: true},
					{Name: "website_id", Label: "Website", Type: "char"},
					{Name: "currency_id", Label: "Currency", Type: "char"},
					{Name: "pricelist_id", Label: "Pricelist", Type: "char"},
					{Name: "price", Label: "Price", Type: "decimal"},
				},
			},
		},

		// ── Pricelists ──────────────────────────────────────────
		kernel.ViewDef{
			ID:       "product_pricelist_list",
			Name:     "Pricelists",
			Model:    "product_pricelists",
			Module:   "ecommerce",
			Type:     "list",
			Priority: 16,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Sortable: true, Searchable: true},
					{Name: "currency_id", Label: "Currency", Type: "char"},
					{Name: "discount_policy", Label: "Discount Policy", Type: "selection"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
		kernel.ViewDef{
			ID:       "product_pricelist_form",
			Name:     "Pricelist",
			Model:    "product_pricelists",
			Module:   "ecommerce",
			Type:     "form",
			Priority: 20,
			Arch: kernel.ViewArch{
				Fields: []kernel.ViewField{
					{Name: "name", Label: "Name", Type: "char", Required: true},
					{Name: "currency_id", Label: "Currency", Type: "char", Required: true},
					{Name: "company_id", Label: "Company", Type: "char"},
					{Name: "discount_policy", Label: "Discount Policy", Type: "selection"},
					{Name: "sequence", Label: "Sequence", Type: "integer"},
					{Name: "is_active", Label: "Active", Type: "boolean"},
				},
			},
		},
	)
}
