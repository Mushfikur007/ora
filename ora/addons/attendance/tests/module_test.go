package attendance_test

import (
	"testing"

	"ora-erp/addons/attendance"
)

func TestModuleName(t *testing.T) {
	m := attendance.New()
	if m.Name() != "attendance" {
		t.Errorf("expected module name 'attendance', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := attendance.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
