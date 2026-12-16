// Package web generates a self-contained static HTML export of collection data.
package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The web view is authored as three source files for readability: the HTML
// shell, the stylesheet, and the script. All three are embedded and inlined
// into a single self-contained index.html at generation time, so the output
// still has no external dependencies.
//
//go:embed templates/index.html templates/app.css templates/app.js
var templateFS embed.FS

// Column describes a rendered column for the web UI.
type Column struct {
	Key    string   `json:"key"`
	Label  string   `json:"label"`
	Type   string   `json:"type"`
	Values []string `json:"values,omitempty"` // populated for enum columns
}

// CollectionData is the JSON payload for a single collection in the web export.
type CollectionData struct {
	Name        string           `json:"name"`
	DisplayName string           `json:"display_name"`
	Columns     []Column         `json:"columns"`
	Rows        []map[string]any `json:"rows"`
}

// pageData holds values injected into the HTML template.
//
// AppCSS and AppJS are the embedded stylesheet and script. They are trusted,
// static assets, so they are typed template.CSS and template.JS to be inlined
// verbatim rather than contextually escaped. DataJSON is likewise inlined
// verbatim; its safety comes from encoding/json escaping <, > and & in the
// marshalled payload, which prevents a </script> breakout.
type pageData struct {
	Title      string
	ExportedAt string
	DataJSON   template.JS
	AppCSS     template.CSS
	AppJS      template.JS
}

// Generate writes a self-contained static site to outputDir.
//
// The output is a single index.html with all data and assets inlined, plus an
// empty .nojekyll file. The directory can be served by any static host: open
// index.html directly from disk, or push the directory to GitHub Pages, Netlify,
// Cloudflare Pages, or an S3 bucket with no build step.
func Generate(outputDir string, collections []CollectionData) (err error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	tmplBytes, err := templateFS.ReadFile("templates/index.html")
	if err != nil {
		return fmt.Errorf("reading template: %w", err)
	}

	css, err := templateFS.ReadFile("templates/app.css")
	if err != nil {
		return fmt.Errorf("reading stylesheet: %w", err)
	}

	js, err := templateFS.ReadFile("templates/app.js")
	if err != nil {
		return fmt.Errorf("reading script: %w", err)
	}

	tmpl, err := template.New("index").Parse(string(tmplBytes))
	if err != nil {
		return fmt.Errorf("parsing template: %w", err)
	}

	normaliseBooleans(collections)

	dataJSON, err := json.Marshal(collections)
	if err != nil {
		return fmt.Errorf("marshalling collection data: %w", err)
	}

	pd := pageData{
		Title:      "graydex",
		ExportedAt: time.Now().UTC().Format("2006-01-02 15:04 UTC"),
		DataJSON:   template.JS(dataJSON),
		AppCSS:     template.CSS(css),
		AppJS:      template.JS(js),
	}

	out, err := os.Create(filepath.Join(outputDir, "index.html"))
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer func() {
		if cerr := out.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("closing output file: %w", cerr)
		}
	}()

	if err := tmpl.Execute(out, pd); err != nil {
		return fmt.Errorf("executing template: %w", err)
	}

	// GitHub Pages runs Jekyll by default, which ignores files and directories
	// beginning with an underscore. An empty .nojekyll disables that processing
	// and serves the directory verbatim.
	nojekyll := filepath.Join(outputDir, ".nojekyll")
	if err := os.WriteFile(nojekyll, nil, 0644); err != nil {
		return fmt.Errorf("writing .nojekyll: %w", err)
	}

	return nil
}

// Summarise collapses a per-row collection into an owned-inventory view: it
// drops the unique id column, groups rows that are identical across every
// remaining column except "quantity", and sums their quantity. This turns
// multiple purchases of the same item (distinct rows in the stored data) into a
// single row showing how many are owned. Distinct items keep the order of their
// first appearance so the output is deterministic. If there is no "quantity"
// column the rows are still de-duplicated on their other columns.
func Summarise(data CollectionData) CollectionData {
	const idKey = "id"
	const quantityKey = "quantity"

	cols := make([]Column, 0, len(data.Columns))
	hasQuantity := false
	for _, c := range data.Columns {
		if c.Key == idKey {
			continue // the id is unique per row: it can neither be grouped nor shown
		}
		if c.Key == quantityKey {
			hasQuantity = true
		}
		cols = append(cols, c)
	}

	var keyCols []string
	for _, c := range cols {
		if c.Key == quantityKey {
			continue
		}
		keyCols = append(keyCols, c.Key)
	}

	var order []string
	groups := make(map[string]map[string]any)
	for _, row := range data.Rows {
		key := groupKey(row, keyCols)
		if existing, ok := groups[key]; ok {
			if hasQuantity {
				existing[quantityKey] = quantityOf(existing[quantityKey]) + quantityOf(row[quantityKey])
			}
			continue
		}
		merged := make(map[string]any, len(cols))
		for _, c := range cols {
			merged[c.Key] = row[c.Key]
		}
		if hasQuantity {
			merged[quantityKey] = quantityOf(row[quantityKey])
		}
		groups[key] = merged
		order = append(order, key)
	}

	rows := make([]map[string]any, 0, len(order))
	for _, key := range order {
		rows = append(rows, groups[key])
	}

	return CollectionData{
		Name:        data.Name,
		DisplayName: data.DisplayName,
		Columns:     cols,
		Rows:        rows,
	}
}

// groupKey builds a stable identity string from the given columns of a row. The
// unit separator (0x1f) delimits values so distinct combinations cannot collide.
func groupKey(row map[string]any, keyCols []string) string {
	var b strings.Builder
	for _, k := range keyCols {
		fmt.Fprintf(&b, "%v", row[k])
		b.WriteByte(0x1f)
	}
	return b.String()
}

// quantityOf coerces a stored quantity value to an int. SQLite integers arrive
// as int64; other numeric forms are handled defensively. A missing or
// non-numeric value counts as zero.
func quantityOf(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

// normaliseBooleans converts stored boolean values into real Go booleans for
// every column typed "bool", so the exported JSON renders them as true/false
// rather than the SQLite integer form 1/0. The row maps are mutated in place.
func normaliseBooleans(collections []CollectionData) {
	for _, data := range collections {
		var boolKeys []string
		for _, c := range data.Columns {
			if c.Type == "bool" {
				boolKeys = append(boolKeys, c.Key)
			}
		}
		if len(boolKeys) == 0 {
			continue
		}
		for _, row := range data.Rows {
			for _, k := range boolKeys {
				if v, ok := row[k]; ok {
					row[k] = toBool(v)
				}
			}
		}
	}
}

// toBool coerces a stored value to a bool. SQLite booleans arrive as int64 0/1;
// other numeric forms are handled defensively. A nil value is left as nil so it
// still renders as an empty cell rather than a spurious false.
func toBool(v any) any {
	switch n := v.(type) {
	case bool:
		return n
	case int64:
		return n != 0
	case int:
		return n != 0
	case float64:
		return n != 0
	default:
		return v
	}
}

// LabelFromName converts a snake_case field name to a Title Case label.
func LabelFromName(name string) string {
	parts := strings.Split(name, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}
