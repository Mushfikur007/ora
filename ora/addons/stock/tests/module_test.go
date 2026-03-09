package stock_test

import (
	"testing"

	"ora-erp/addons/stock"
)

func TestModuleName(t *testing.T) {
	m := stock.New()
	if m.Name() != "stock" {
		t.Errorf("expected module name 'stock', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := stock.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
