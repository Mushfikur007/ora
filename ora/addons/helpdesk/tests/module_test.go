package helpdesk_test

import (
	"testing"

	"ora-erp/addons/helpdesk"
)

func TestModuleName(t *testing.T) {
	m := helpdesk.New()
	if m.Name() != "helpdesk" {
		t.Errorf("expected module name 'helpdesk', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := helpdesk.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
