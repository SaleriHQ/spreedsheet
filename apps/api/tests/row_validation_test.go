package tests

import (
	"testing"

	"spreadsheet/api/internal/handler"
	"spreadsheet/api/internal/model"
)

func TestValidateRowData_AcceptsValidData(t *testing.T) {
	cols := []model.Column{
		{ID: "name", Name: "Name", Type: "text"},
		{ID: "age", Name: "Age", Type: "number"},
		{ID: "active", Name: "Active", Type: "checkbox"},
		{ID: "start", Name: "Start", Type: "date"},
	}

	data := map[string]interface{}{
		"name":   "alice",
		"age":    float64(18),
		"active": true,
		"start":  "2026-05-21",
	}

	if err := handler.ValidateRowData(data, cols); err != nil {
		t.Fatalf("ValidateRowData() unexpected error = %v", err)
	}
}

func TestValidateRowData_RejectsUnknownColumn(t *testing.T) {
	cols := []model.Column{
		{ID: "name", Name: "Name", Type: "text"},
	}

	data := map[string]interface{}{
		"unknown": "x",
	}

	if err := handler.ValidateRowData(data, cols); err == nil {
		t.Fatal("ValidateRowData() error = nil, want non-nil")
	}
}

func TestValidateRowData_RejectsAutoNumberInput(t *testing.T) {
	cols := []model.Column{
		{ID: "_autoNumber", Name: "Auto Number", Type: "autoNumber"},
	}

	data := map[string]interface{}{
		"_autoNumber": float64(3),
	}

	if err := handler.ValidateRowData(data, cols); err == nil {
		t.Fatal("ValidateRowData() error = nil, want non-nil")
	}
}

func TestParseDate(t *testing.T) {
	if _, err := handler.ParseDate("2026-05-21"); err != nil {
		t.Fatalf("ParseDate(valid) error = %v", err)
	}
	if _, err := handler.ParseDate("2026/05/21"); err == nil {
		t.Fatal("ParseDate(invalid) error = nil, want non-nil")
	}
}
