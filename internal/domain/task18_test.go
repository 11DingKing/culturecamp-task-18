package domain

import "testing"

func TestExportContinuesAfterFullPage(t *testing.T) {
	next, done := NextExportPage(0, ExportPageSize)
	if done {
		t.Fatal("export stopped after a full first page")
	}
	if next != ExportPageSize {
		t.Fatalf("next offset = %d", next)
	}
}
