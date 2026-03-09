package event_test

import (
	"testing"

	"ora-erp/addons/event"
)

func TestModuleName(t *testing.T) {
	m := event.New()
	if m.Name() != "event" {
		t.Errorf("expected module name 'event', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := event.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
