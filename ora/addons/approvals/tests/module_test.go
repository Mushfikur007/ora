package approvals_test

import (
	"testing"

	"ora-erp/addons/approvals"
)

func TestModuleName(t *testing.T) {
	m := approvals.New()
	if m.Name() != "approvals" {
		t.Errorf("expected module name 'approvals', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := approvals.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
