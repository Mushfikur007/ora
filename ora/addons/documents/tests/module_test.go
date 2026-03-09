package documents_test

import (
	"testing"

	"ora-erp/addons/documents"
)

func TestModuleName(t *testing.T) {
	m := documents.New()
	if m.Name() != "documents" {
		t.Errorf("expected module name 'documents', got %q", m.Name())
	}
}

func TestNewModule(t *testing.T) {
	m := documents.New()
	if m == nil {
		t.Fatal("expected non-nil module")
	}
}
