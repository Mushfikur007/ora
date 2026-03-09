package website_test

import (
	"testing"

	"ora-erp/addons/website"
)

func TestModuleName(t *testing.T) {
	m := website.New()
	if m.Name() != "website" {
		t.Errorf("expected module name 'website', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := website.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
