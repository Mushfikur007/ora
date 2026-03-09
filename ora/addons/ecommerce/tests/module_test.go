package ecommerce_test

import (
	"testing"

	"ora-erp/addons/ecommerce"
)

func TestModuleName(t *testing.T) {
	m := ecommerce.New()
	if m.Name() != "ecommerce" {
		t.Errorf("expected module name 'ecommerce', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := ecommerce.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
