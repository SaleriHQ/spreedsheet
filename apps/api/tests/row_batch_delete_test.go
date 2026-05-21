package tests

import (
	"testing"

	"spreadsheet/api/internal/handler"
	"spreadsheet/api/internal/model"
)

func TestBuildBatchDeletePayload(t *testing.T) {
	rowIDs := []string{"r1", "r2"}
	rows := []model.Row{
		{ID: "r1", TableID: "t1", Data: model.JSONMap{"name": "a"}, CreatedBy: "u1"},
		{ID: "r2", TableID: "t1", Data: model.JSONMap{"name": "b"}, CreatedBy: "u1"},
	}

	payload := handler.BuildBatchDeletePayload(rowIDs, rows)

	gotIDs, ok := payload["row_ids"].([]string)
	if !ok || len(gotIDs) != 2 {
		t.Fatalf("row_ids invalid payload: %#v", payload["row_ids"])
	}

	deleted, ok := payload["deleted_count"].(int)
	if !ok || deleted != 2 {
		t.Fatalf("deleted_count invalid payload: %#v", payload["deleted_count"])
	}

	snaps, ok := payload["rows_snapshot"].([]map[string]interface{})
	if !ok || len(snaps) != 2 {
		t.Fatalf("rows_snapshot invalid payload: %#v", payload["rows_snapshot"])
	}
}
