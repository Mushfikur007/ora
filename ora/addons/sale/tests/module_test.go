package sale_test

import (
	"testing"

	"ora-erp/addons/sale"
)

func TestModuleName(t *testing.T) {
	m := sale.New()
	if m.Name() != "sale" {
		t.Errorf("expected module name 'sale', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := sale.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
