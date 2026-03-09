package leave_test

import (
	"testing"

	"ora-erp/addons/leave"
)

func TestModuleName(t *testing.T) {
	m := leave.New()
	if m.Name() != "leave" {
		t.Errorf("expected module name 'leave', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := leave.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
