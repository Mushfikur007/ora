package calendar_test

import (
	"testing"

	"ora-erp/addons/calendar"
)

func TestModuleName(t *testing.T) {
	m := calendar.New()
	if m.Name() != "calendar" {
		t.Errorf("expected module name 'calendar', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := calendar.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
