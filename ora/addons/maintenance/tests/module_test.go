package maintenance_test

import (
	"testing"

	"ora-erp/addons/maintenance"
)

func TestModuleName(t *testing.T) {
	m := maintenance.New()
	if m.Name() != "maintenance" {
		t.Errorf("expected module name 'maintenance', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := maintenance.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
