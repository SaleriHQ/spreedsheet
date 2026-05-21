package tests

import (
	"testing"

	"spreadsheet/api/internal/handler"
)

func TestIsOptionColumnType(t *testing.T) {
	if !handler.IsOptionColumnType("select") {
		t.Fatalf("select should be option column type")
	}
	if !handler.IsOptionColumnType("multiSelect") {
		t.Fatalf("multiSelect should be option column type")
	}
	if handler.IsOptionColumnType("text") {
		t.Fatalf("text should not be option column type")
	}
}
