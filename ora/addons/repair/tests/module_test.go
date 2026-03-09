package repair_test

import (
	"testing"

	"ora-erp/addons/repair"
)

func TestModuleName(t *testing.T) {
	m := repair.New()
	if m.Name() != "repair" {
		t.Errorf("expected module name 'repair', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := repair.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
