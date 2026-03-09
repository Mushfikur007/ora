// Package data provides seed data for the ecommerce module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into ecommerce tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO ecommerce_carts (id, partner_id, website_id, state, amount_total)
		 VALUES
			('cart-001', 'partner-001', 'ws-001', 'draft', 150.00),
			('cart-002', 'partner-002', 'ws-001', 'sale', 320.50)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO ecommerce_cart_lines (id, cart_id, product_id, qty, price_unit)
		 VALUES
			('cl-001', 'cart-001', 'prod-001', 2, 50.00),
			('cl-002', 'cart-001', 'prod-002', 1, 50.00),
			('cl-003', 'cart-002', 'prod-003', 3, 106.83)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO payment_providers (id, name, code, state)
		 VALUES
			('pp-001', 'Stripe', 'stripe', 'enabled'),
			('pp-002', 'PayPal', 'paypal', 'test')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO payment_transactions (id, reference, provider_id, partner_id, amount, currency_id, state)
		 VALUES
			('tx-001', 'TX-20240320-001', 'pp-001', 'partner-002', 320.50, 'USD', 'done')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO product_pricelists (id, name, currency_id, discount_policy)
		 VALUES
			('pl-001', 'Public Pricelist', 'USD', 'with_discount'),
			('pl-002', 'VIP Pricelist', 'USD', 'without_discount')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO product_wishlist (id, partner_id, product_id, website_id, price)
		 VALUES
			('wish-001', 'partner-001', 'prod-003', 'ws-001', 106.83)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
