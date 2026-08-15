// Package exporter writes collection data to CSV and JSON formats.
package exporter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
)

// WriteCSV writes rows as CSV to w, with a header row derived from the first row's keys.
// Columns are sorted for deterministic output, with id always first.
func WriteCSV(w io.Writer, rows []map[string]any) error {
	if len(rows) == 0 {
		return nil
	}

	cols := columnOrder(rows[0])

	cw := csv.NewWriter(w)

	if err := cw.Write(cols); err != nil {
		return fmt.Errorf("writing CSV header: %w", err)
	}

	for _, row := range rows {
		record := make([]string, len(cols))
		for i, col := range cols {
			record[i] = formatValue(row[col])
		}
		if err := cw.Write(record); err != nil {
			return fmt.Errorf("writing CSV row: %w", err)
		}
	}

	cw.Flush()
	return cw.Error()
}

// WriteJSON writes rows as a JSON array to w.
func WriteJSON(w io.Writer, rows []map[string]any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rows); err != nil {
		return fmt.Errorf("encoding JSON: %w", err)
	}
	return nil
}

// formatValue renders a DB row value as a string for CSV output.
func formatValue(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

// columnOrder returns a deterministic column order, with id first, then alphabetical.
func columnOrder(row map[string]any) []string {
	cols := make([]string, 0, len(row))
	for k := range row {
		if k != "id" {
			cols = append(cols, k)
		}
	}
	sort.Strings(cols)
	return append([]string{"id"}, cols...)
}
