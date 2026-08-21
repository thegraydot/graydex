// Package importer parses CSV and JSON files and validates rows against a collection schema.
//
// The importer only parses and validates; it does not write to the database.
// Validation is all-or-nothing: Parse returns the full set of valid rows only
// when every row passes. If any row fails, it returns the validation errors and
// no rows, so the caller never performs a partial import.
package importer

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/thegraydot/graydex/internal/collection"
	"github.com/thegraydot/graydex/internal/schema"
)

// Format identifies the input file format.
type Format string

const (
	FormatCSV  Format = "csv"
	FormatJSON Format = "json"
)

// HasHeader controls whether the first CSV row is treated as a header.
type HasHeader bool

const (
	WithHeader    HasHeader = true
	WithoutHeader HasHeader = false
)

// Result summarises a parse and validation pass.
type Result struct {
	// Rows holds the validated rows, populated only when Errors is empty.
	Rows []map[string]any
	// Errors holds every validation failure found. When non-empty, Rows is nil.
	Errors []RowError
}

// Valid reports whether every parsed row passed validation.
func (r Result) Valid() bool {
	return len(r.Errors) == 0
}

// RowError records a validation failure for a specific input row.
type RowError struct {
	Row int
	Err error
}

func (e RowError) Error() string {
	return fmt.Sprintf("row %d: %v", e.Row, e.Err)
}

// Options configures a parse operation.
type Options struct {
	Format    Format
	HasHeader HasHeader
}

// DetectFormat infers the input format from a file extension, defaulting to CSV.
func DetectFormat(path string) Format {
	if strings.EqualFold(filepath.Ext(path), ".json") {
		return FormatJSON
	}
	return FormatCSV
}

// Parse reads the input from r and validates every row against the collection schema.
//
// Parsing is all-or-nothing: if any row fails validation, the returned Result
// contains every error and no rows. Only when all rows are valid does Result.Rows
// hold the parsed values. This guarantees the caller never writes a partial import.
func Parse(r io.Reader, c *schema.Collection, opts Options) (Result, error) {
	if opts.Format == FormatJSON {
		return parseJSON(r, c)
	}
	return parseCSV(r, c, opts)
}

// parseCSV reads CSV rows and validates them against the schema.
func parseCSV(r io.Reader, c *schema.Collection, opts Options) (Result, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1 // allow variable field counts, we validate ourselves

	var headers []string
	var result Result
	var validRows []map[string]any
	rowNum := 0

	for {
		record, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Result{}, fmt.Errorf("reading CSV: %w", err)
		}

		rowNum++

		// First row: either extract headers or use schema field names
		if rowNum == 1 {
			if opts.HasHeader == WithHeader {
				headers = normaliseHeaders(record)
				continue
			}
			// No header row: map columns positionally to schema fields
			headers = schemaHeaders(c)
		}

		raw := make(map[string]string, len(headers))
		for i, h := range headers {
			if i < len(record) {
				raw[h] = strings.TrimSpace(record[i])
			}
		}

		values, err := mapRow(raw, c)
		if err != nil {
			result.Errors = append(result.Errors, RowError{Row: rowNum, Err: err})
			continue
		}
		validRows = append(validRows, values)
	}

	if len(result.Errors) == 0 {
		result.Rows = validRows
	}
	return result, nil
}

// parseJSON reads a JSON array of objects and validates them against the schema.
// Every value is converted to its string form before validation so that both
// JSON-native types and quoted strings are accepted for any field.
func parseJSON(r io.Reader, c *schema.Collection) (Result, error) {
	var records []map[string]any
	dec := json.NewDecoder(r)
	if err := dec.Decode(&records); err != nil {
		return Result{}, fmt.Errorf("reading JSON: %w (expected an array of objects)", err)
	}

	var result Result
	var validRows []map[string]any

	for i, record := range records {
		raw := make(map[string]string, len(record))
		for k, v := range record {
			raw[normaliseName(k)] = jsonValueToString(v)
		}

		values, err := mapRow(raw, c)
		if err != nil {
			result.Errors = append(result.Errors, RowError{Row: i + 1, Err: err})
			continue
		}
		validRows = append(validRows, values)
	}

	if len(result.Errors) == 0 {
		result.Rows = validRows
	}
	return result, nil
}

// jsonValueToString renders a decoded JSON value as the string form the schema
// coercion layer expects. Nulls become the empty string so optional fields are
// correctly treated as absent.
func jsonValueToString(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		// Render whole numbers without a trailing .0 so int fields parse cleanly
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprintf("%g", t)
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", t))
	}
}

// mapRow converts a raw name-to-string map into a values map validated against
// the schema. Unknown keys are ignored. Required fields that are missing or
// empty produce an error.
func mapRow(raw map[string]string, c *schema.Collection) (map[string]any, error) {
	values := make(map[string]any, len(c.Fields))

	for _, f := range c.Fields {
		rawVal, present := raw[f.Name]

		if !present || rawVal == "" {
			if f.Required {
				return nil, fmt.Errorf("required field %q is missing or empty", f.Name)
			}
			if f.Default != nil {
				values[f.Name] = f.Default
			}
			continue
		}

		coerced, err := collection.CoerceValue(f, rawVal)
		if err != nil {
			return nil, fmt.Errorf("field %q: %w", f.Name, err)
		}
		if coerced != nil {
			values[f.Name] = coerced
		}
	}

	return values, nil
}

// normaliseHeaders lowercases and trims header names, replacing spaces with
// underscores to match schema field naming conventions.
func normaliseHeaders(record []string) []string {
	headers := make([]string, len(record))
	for i, h := range record {
		headers[i] = normaliseName(h)
	}
	return headers
}

// normaliseName converts an input column or key name to schema field naming style.
func normaliseName(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ToLower(s)
	return strings.ReplaceAll(s, " ", "_")
}

// schemaHeaders returns field names in schema order, used when a CSV has no header row.
func schemaHeaders(c *schema.Collection) []string {
	names := make([]string, len(c.Fields))
	for i, f := range c.Fields {
		names[i] = f.Name
	}
	return names
}

// DetectHeader reads the first row of a CSV and reports whether it looks like
// a header row by checking if any value matches a schema field name.
func DetectHeader(r io.ReadSeeker, c *schema.Collection) (HasHeader, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true

	record, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return WithoutHeader, nil
	}
	if err != nil {
		return WithoutHeader, fmt.Errorf("reading first row: %w", err)
	}

	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return WithoutHeader, fmt.Errorf("seeking to start: %w", err)
	}

	fieldNames := make(map[string]bool, len(c.Fields))
	for _, f := range c.Fields {
		fieldNames[f.Name] = true
	}

	normalised := normaliseHeaders(record)
	matches := 0
	for _, h := range normalised {
		if fieldNames[h] {
			matches++
		}
	}

	// If at least half the columns match field names, treat as header
	if matches > 0 && matches >= len(normalised)/2 {
		return WithHeader, nil
	}
	return WithoutHeader, nil
}
