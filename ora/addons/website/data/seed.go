// Package data provides seed data for the website module.
package data

import (
	"context"

	"ora-erp/kernel"
)

// Seed inserts demo records into website tables.
func Seed(db *kernel.DB) error {
	ctx := context.Background()
	queries := []string{
		`INSERT INTO websites (id, name, domain, default_lang_id)
		 VALUES
			('ws-001', 'Main Website', 'www.example.com', 'en_US'),
			('ws-002', 'Shop', 'shop.example.com', 'en_US')
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO website_pages (id, name, url, website_id, is_published)
		 VALUES
			('wp-001', 'Home', '/', 'ws-001', true),
			('wp-002', 'About Us', '/about', 'ws-001', true),
			('wp-003', 'Contact', '/contact', 'ws-001', false)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO website_menus (id, name, url, website_id, sequence)
		 VALUES
			('wm-001', 'Home', '/', 'ws-001', 1),
			('wm-002', 'About', '/about', 'ws-001', 2),
			('wm-003', 'Contact', '/contact', 'ws-001', 3)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO website_visitors (id, name, website_id, page_count, visit_count)
		 VALUES
			('wv-001', 'Visitor 1', 'ws-001', 12, 3),
			('wv-002', 'Visitor 2', 'ws-001', 5, 1)
		 ON CONFLICT DO NOTHING`,

		`INSERT INTO website_redirects (id, url_from, url_to, redirect_type, website_id)
		 VALUES
			('wr-001', '/old-about', '/about', '301', 'ws-001'),
			('wr-002', '/legacy', '/home', '302', 'ws-001')
		 ON CONFLICT DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
