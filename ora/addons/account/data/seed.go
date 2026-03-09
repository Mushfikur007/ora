package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts sample/demo data for key account tables.
// Uses fixed UUIDs and ON CONFLICT DO NOTHING so it is safe to run repeatedly.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		// ── Journals ────────────────────────────────────────
		`INSERT INTO account_journals (id, name, code, journal_type, currency)
		 VALUES ('00000000-0000-0000-0000-000000000101', 'Bank', 'BNK1', 'bank', 'USD')
		 ON CONFLICT DO NOTHING`,
		`INSERT INTO account_journals (id, name, code, journal_type, currency)
		 VALUES ('00000000-0000-0000-0000-000000000102', 'Cash', 'CSH1', 'cash', 'USD')
		 ON CONFLICT DO NOTHING`,
		`INSERT INTO account_journals (id, name, code, journal_type, currency)
		 VALUES ('00000000-0000-0000-0000-000000000103', 'Sales', 'INV', 'sale', 'USD')
		 ON CONFLICT DO NOTHING`,

		// ── Accounts ────────────────────────────────────────
		`INSERT INTO account_accounts (id, name, code, account_type, reconcile)
		 VALUES ('00000000-0000-0000-0000-000000000201', 'Accounts Receivable', '1100', 'asset_receivable', true)
		 ON CONFLICT DO NOTHING`,
		`INSERT INTO account_accounts (id, name, code, account_type, reconcile)
		 VALUES ('00000000-0000-0000-0000-000000000202', 'Accounts Payable', '2100', 'liability_payable', true)
		 ON CONFLICT DO NOTHING`,
		`INSERT INTO account_accounts (id, name, code, account_type, reconcile)
		 VALUES ('00000000-0000-0000-0000-000000000203', 'Bank Account', '1010', 'asset_cash', false)
		 ON CONFLICT DO NOTHING`,

		// ── Taxes ───────────────────────────────────────────
		`INSERT INTO account_taxes (id, name, tax_type, amount_type, amount)
		 VALUES ('00000000-0000-0000-0000-000000000301', 'VAT 20%', 'sale', 'percent', 20.0000)
		 ON CONFLICT DO NOTHING`,
		`INSERT INTO account_taxes (id, name, tax_type, amount_type, amount)
		 VALUES ('00000000-0000-0000-0000-000000000302', 'VAT 10%', 'sale', 'percent', 10.0000)
		 ON CONFLICT DO NOTHING`,
		`INSERT INTO account_taxes (id, name, tax_type, amount_type, amount)
		 VALUES ('00000000-0000-0000-0000-000000000303', 'Purchase VAT 20%', 'purchase', 'percent', 20.0000)
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
