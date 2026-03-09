package mrp_test

import (
	"testing"

	"ora-erp/addons/mrp"
)

func TestModuleName(t *testing.T) {
	m := mrp.New()
	if m.Name() != "mrp" {
		t.Errorf("expected module name 'mrp', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := mrp.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
