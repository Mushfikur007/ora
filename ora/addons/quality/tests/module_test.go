package quality_test

import (
	"testing"

	"ora-erp/addons/quality"
)

func TestModuleName(t *testing.T) {
	m := quality.New()
	if m.Name() != "quality" {
		t.Errorf("expected module name 'quality', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := quality.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
