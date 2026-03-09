package fleet_test

import (
	"testing"

	"ora-erp/addons/fleet"
)

func TestModuleName(t *testing.T) {
	m := fleet.New()
	if m.Name() != "fleet" {
		t.Errorf("expected module name 'fleet', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := fleet.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
