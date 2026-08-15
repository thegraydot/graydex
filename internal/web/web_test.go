package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLabelFromName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single word", input: "title", want: "Title"},
		{name: "snake case", input: "card_name", want: "Card Name"},
		{name: "three parts", input: "full_barcode_id", want: "Full Barcode Id"},
		{name: "already capitalised", input: "Title", want: "Title"},
		{name: "empty", input: "", want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := LabelFromName(tc.input); got != tc.want {
				t.Errorf("LabelFromName(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestSummarise(t *testing.T) {
	t.Parallel()

	data := CollectionData{
		Name:        "wow",
		DisplayName: "WoW",
		Columns: []Column{
			{Key: "id", Label: "ID", Type: "string"},
			{Key: "product_name", Label: "Product Name", Type: "string"},
			{Key: "quantity", Label: "Quantity", Type: "int"},
		},
		Rows: []map[string]any{
			{"id": "a", "product_name": "March of the Legion Booster Pack", "quantity": int64(4)},
			{"id": "b", "product_name": "The Hunt for Illidan Booster Box", "quantity": int64(1)},
			{"id": "c", "product_name": "March of the Legion Booster Pack", "quantity": int64(16)},
			{"id": "d", "product_name": "The Hunt for Illidan Booster Box", "quantity": int64(1)},
			{"id": "e", "product_name": "March of the Legion Booster Pack", "quantity": int64(2)},
		},
	}

	got := Summarise(data)

	// The id column is dropped.
	for _, c := range got.Columns {
		if c.Key == "id" {
			t.Fatalf("Summarise should drop the id column, got columns %+v", got.Columns)
		}
	}

	// Distinct items collapse to one row each, in first-appearance order.
	if len(got.Rows) != 2 {
		t.Fatalf("expected 2 summarised rows, got %d: %+v", len(got.Rows), got.Rows)
	}

	first := got.Rows[0]
	if first["product_name"] != "March of the Legion Booster Pack" || first["quantity"] != 22 {
		t.Errorf("row 0 = %+v, want March of the Legion Booster Pack qty 22", first)
	}
	if _, present := first["id"]; present {
		t.Errorf("summarised row still carries an id: %+v", first)
	}

	second := got.Rows[1]
	if second["product_name"] != "The Hunt for Illidan Booster Box" || second["quantity"] != 2 {
		t.Errorf("row 1 = %+v, want The Hunt for Illidan Booster Box qty 2", second)
	}
}

func TestSummariseDistinguishesOtherColumns(t *testing.T) {
	t.Parallel()

	// Same product name but a differing column (set) must stay separate.
	data := CollectionData{
		Name:        "wow",
		DisplayName: "WoW",
		Columns: []Column{
			{Key: "product_name", Label: "Product Name", Type: "string"},
			{Key: "set_name", Label: "Set Name", Type: "string"},
			{Key: "quantity", Label: "Quantity", Type: "int"},
		},
		Rows: []map[string]any{
			{"product_name": "Booster Pack", "set_name": "Icecrown", "quantity": int64(3)},
			{"product_name": "Booster Pack", "set_name": "Scourgewar", "quantity": int64(5)},
			{"product_name": "Booster Pack", "set_name": "Icecrown", "quantity": int64(2)},
		},
	}

	got := Summarise(data)

	if len(got.Rows) != 2 {
		t.Fatalf("expected 2 rows (grouped by set), got %d: %+v", len(got.Rows), got.Rows)
	}
	if got.Rows[0]["set_name"] != "Icecrown" || got.Rows[0]["quantity"] != 5 {
		t.Errorf("row 0 = %+v, want Icecrown qty 5", got.Rows[0])
	}
}

func TestNormaliseBooleans(t *testing.T) {
	t.Parallel()

	collections := []CollectionData{
		{
			Name:        "wow",
			DisplayName: "WoW",
			Columns: []Column{
				{Key: "sealed", Label: "Sealed", Type: "bool"},
				{Key: "quantity", Label: "Quantity", Type: "int"},
			},
			Rows: []map[string]any{
				{"sealed": int64(1), "quantity": int64(2)},
				{"sealed": int64(0), "quantity": int64(3)},
				{"sealed": nil, "quantity": int64(1)},
			},
		},
	}

	normaliseBooleans(collections)
	rows := collections[0].Rows

	if rows[0]["sealed"] != true {
		t.Errorf("row 0 sealed = %#v, want true", rows[0]["sealed"])
	}
	if rows[1]["sealed"] != false {
		t.Errorf("row 1 sealed = %#v, want false", rows[1]["sealed"])
	}
	if rows[2]["sealed"] != nil {
		t.Errorf("row 2 sealed = %#v, want nil (unchanged)", rows[2]["sealed"])
	}
	// Non-bool columns must be untouched.
	if rows[0]["quantity"] != int64(2) {
		t.Errorf("quantity should be untouched, got %#v", rows[0]["quantity"])
	}
}

func TestGenerate(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	collections := []CollectionData{
		{
			Name:        "comics",
			DisplayName: "Comics",
			Columns: []Column{
				{Key: "id", Label: "ID", Type: "string"},
				{Key: "title", Label: "Title", Type: "string"},
			},
			Rows: []map[string]any{
				{"id": "abc-123", "title": "Action Comics"},
			},
		},
	}

	if err := Generate(dir, collections); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	indexPath := filepath.Join(dir, "index.html")
	b, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatalf("reading index.html: %v", err)
	}
	html := string(b)

	for _, want := range []string{"Comics", "Action Comics", "<!DOCTYPE html>", "viewport"} {
		if !strings.Contains(html, want) {
			t.Errorf("expected %q in generated HTML", want)
		}
	}

	if strings.Contains(html, "{{.DataJSON}}") {
		t.Error("template placeholder was not substituted")
	}
}

func TestGenerateWritesNojekyll(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := Generate(dir, nil); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, ".nojekyll")); err != nil {
		t.Errorf("expected .nojekyll to be written for GitHub Pages: %v", err)
	}
}

func TestGenerateEscapesScriptBreakout(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	collections := []CollectionData{
		{
			Name:        "test",
			DisplayName: "Test",
			Columns:     []Column{{Key: "title", Label: "Title", Type: "string"}},
			Rows: []map[string]any{
				{"title": `</script><script>alert(1)</script>`},
			},
		},
	}

	if err := Generate(dir, collections); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	b, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatalf("reading index.html: %v", err)
	}
	html := string(b)

	// The data block must not contain a literal closing script tag, which would
	// break out of the script element. encoding/json escapes < and > as \u003c
	// and \u003e, so the payload is inert.
	dataStart := strings.Index(html, "const DATA =")
	if dataStart < 0 {
		t.Fatal("could not locate the injected data block")
	}
	dataEnd := strings.Index(html[dataStart:], "\n")
	dataLine := html[dataStart : dataStart+dataEnd]

	if strings.Contains(strings.ToLower(dataLine), "</script>") {
		t.Error("script breakout was not escaped in the injected data")
	}
	if !strings.Contains(dataLine, `\u003c`) {
		t.Error("expected angle brackets to be unicode-escaped in the injected data")
	}
}
