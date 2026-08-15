package exporter

import (
	"encoding/json"
	"strings"
	"testing"
)

func testRows() []map[string]any {
	return []map[string]any{
		{"id": "a1b2c3d4-0000-0000-0000-000000000001", "title": "Action Comics", "year": int64(1938), "purchase_price": 250.00},
		{"id": "a1b2c3d4-0000-0000-0000-000000000002", "title": "Batman", "year": int64(1940), "purchase_price": nil},
	}
}

func TestWriteCSV(t *testing.T) {
	t.Parallel()

	var sb strings.Builder
	if err := WriteCSV(&sb, testRows()); err != nil {
		t.Fatalf("WriteCSV: %v", err)
	}
	out := sb.String()

	for _, want := range []string{"id", "title", "year", "Action Comics", "Batman", "1938"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in CSV output", want)
		}
	}

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 {
		t.Errorf("expected 3 lines (header + 2 rows), got %d", len(lines))
	}
}

func TestWriteCSVEmpty(t *testing.T) {
	t.Parallel()

	var sb strings.Builder
	if err := WriteCSV(&sb, nil); err != nil {
		t.Fatalf("WriteCSV empty: %v", err)
	}
	if sb.Len() != 0 {
		t.Errorf("expected empty output for nil rows, got %q", sb.String())
	}
}

func TestWriteJSON(t *testing.T) {
	t.Parallel()

	var sb strings.Builder
	if err := WriteJSON(&sb, testRows()); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}

	var out []map[string]any
	if err := json.Unmarshal([]byte(sb.String()), &out); err != nil {
		t.Fatalf("JSON not valid: %v", err)
	}
	if len(out) != 2 {
		t.Errorf("expected 2 items in JSON output, got %d", len(out))
	}
}

func TestColumnOrder(t *testing.T) {
	t.Parallel()

	row := map[string]any{"title": "x", "id": "abc-123", "year": 2000, "cost": 5.0}
	cols := columnOrder(row)

	if cols[0] != "id" {
		t.Errorf("expected id first, got %q", cols[0])
	}
	for i := 1; i < len(cols)-1; i++ {
		if cols[i] >= cols[i+1] {
			t.Errorf("columns not sorted: %v", cols)
			break
		}
	}
}
