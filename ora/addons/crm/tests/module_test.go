package crm_test

import (
	"testing"

	"ora-erp/addons/crm"
)

func TestModuleName(t *testing.T) {
	m := crm.New()
	if m.Name() != "crm" {
		t.Errorf("expected module name 'crm', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := crm.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
