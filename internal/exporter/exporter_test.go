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
	tests := []struct {
		name string
		rows []map[string]any
		want string
	}{
		{
			name: "header and rows with a nil value",
			rows: testRows(),
			want: "id,purchase_price,title,year\n" +
				"a1b2c3d4-0000-0000-0000-000000000001,250,Action Comics,1938\n" +
				"a1b2c3d4-0000-0000-0000-000000000002,,Batman,1940\n",
		},
		{
			name: "nil rows write nothing",
			rows: nil,
			want: "",
		},
		{
			name: "empty slice writes nothing",
			rows: []map[string]any{},
			want: "",
		},
		{
			name: "value containing a comma is quoted",
			rows: []map[string]any{{"id": "1", "title": "Batman, Detective"}},
			want: "id,title\n1,\"Batman, Detective\"\n",
		},
		{
			// Columns come from the first row only, so a key that appears later is
			// not a column and its value is dropped rather than shifting the rows.
			name: "columns come from the first row",
			rows: []map[string]any{
				{"id": "1", "title": "First"},
				{"id": "2", "title": "Second", "extra": "dropped"},
			},
			want: "id,title\n1,First\n2,Second\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var sb strings.Builder
			if err := WriteCSV(&sb, tc.rows); err != nil {
				t.Fatalf("WriteCSV: %v", err)
			}
			if got := sb.String(); got != tc.want {
				t.Errorf("WriteCSV wrote:\n%q\nwant:\n%q", got, tc.want)
			}
		})
	}
}

func TestWriteJSON(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		rows    []map[string]any
		wantLen int
	}{
		{name: "two rows", rows: testRows(), wantLen: 2},
		{name: "single row", rows: testRows()[:1], wantLen: 1},
		{name: "nil rows encode as JSON null", rows: nil, wantLen: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var sb strings.Builder
			if err := WriteJSON(&sb, tc.rows); err != nil {
				t.Fatalf("WriteJSON: %v", err)
			}
			var got []map[string]any
			if err := json.Unmarshal([]byte(sb.String()), &got); err != nil {
				t.Fatalf("output is not valid JSON: %v", err)
			}
			if len(got) != tc.wantLen {
				t.Errorf("decoded %d item(s), want %d", len(got), tc.wantLen)
			}
		})
	}
}

func TestFormatValue(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input any
		want  string
	}{
		{name: "nil becomes empty", input: nil, want: ""},
		{name: "string unchanged", input: "Action Comics", want: "Action Comics"},
		{name: "empty string stays empty", input: "", want: ""},
		{name: "int64", input: int64(1938), want: "1938"},
		{name: "whole float drops the decimal", input: 250.00, want: "250"},
		{name: "fractional float", input: 12.5, want: "12.5"},
		{name: "bool", input: true, want: "true"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := formatValue(tc.input); got != tc.want {
				t.Errorf("formatValue(%#v) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestColumnOrder(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		row  map[string]any
		want []string
	}{
		{
			name: "id first then alphabetical",
			row:  map[string]any{"title": "x", "id": "abc-123", "year": 2000, "cost": 5.0},
			want: []string{"id", "cost", "title", "year"},
		},
		{
			name: "id only",
			row:  map[string]any{"id": "abc-123"},
			want: []string{"id"},
		},
		{
			// id is prepended unconditionally, so a row without one still reports it
			// and WriteCSV emits an empty leading column rather than dropping it.
			name: "absent id is still prepended",
			row:  map[string]any{"title": "x"},
			want: []string{"id", "title"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := columnOrder(tc.row)
			if len(got) != len(tc.want) {
				t.Fatalf("columnOrder() = %v, want %v", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("columnOrder() = %v, want %v", got, tc.want)
				}
			}
		})
	}
}
