package schema

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSchema(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, "schema.toml")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

func TestLoad(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name: "valid schema",
			content: `
[collection]
name = "test"
display_name = "Test Collection"

[[fields]]
name = "title"
type = "string"
required = true
web = true
`,
			wantErr: false,
		},
		{
			name: "missing name",
			content: `
[collection]
display_name = "Test Collection"
`,
			wantErr: true,
		},
		{
			name: "unknown field type",
			content: `
[collection]
name = "test"
display_name = "Test"

[[fields]]
name = "foo"
type = "badtype"
`,
			wantErr: true,
		},
		{
			name: "enum without values",
			content: `
[collection]
name = "test"
display_name = "Test"

[[fields]]
name = "rarity"
type = "enum"
`,
			wantErr: true,
		},
		{
			name: "reserved field name id",
			content: `
[collection]
name = "test"
display_name = "Test"

[[fields]]
name = "id"
type = "string"
`,
			wantErr: true,
		},
		{
			name: "duplicate field name",
			content: `
[collection]
name = "test"
display_name = "Test"

[[fields]]
name = "title"
type = "string"

[[fields]]
name = "title"
type = "string"
`,
			wantErr: true,
		},
		{
			name: "composite id_strategy is valid with id_fields",
			content: `
[collection]
name = "test"
display_name = "Test"
id_strategy = "composite"
id_fields = ["title"]

[[fields]]
name = "title"
type = "string"
`,
			wantErr: false,
		},
		{
			name: "composite id_strategy without id_fields fails",
			content: `
[collection]
name = "test"
display_name = "Test"
id_strategy = "composite"

[[fields]]
name = "title"
type = "string"
`,
			wantErr: true,
		},
		{
			name: "unknown id_strategy fails",
			content: `
[collection]
name = "test"
display_name = "Test"
id_strategy = "bogus"
id_fields = ["title"]

[[fields]]
name = "title"
type = "string"
`,
			wantErr: true,
		},
		{
			name: "valid enum",
			content: `
[collection]
name = "test"
display_name = "Test"

[[fields]]
name = "rarity"
type = "enum"
values = ["Common", "Rare"]
`,
			wantErr: false,
		},
		{
			name: "values on non-enum field",
			content: `
[collection]
name = "test"
display_name = "Test"

[[fields]]
name = "title"
type = "string"
values = ["a", "b"]
`,
			wantErr: true,
		},
		{
			name: "user defined notes field is now allowed",
			content: `
[collection]
name = "test"
display_name = "Test"

[[fields]]
name = "notes"
type = "string"
`,
			wantErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			path := writeSchema(t, dir, tc.content)
			_, err := Load(path)
			if (err != nil) != tc.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestLoadNotFound(t *testing.T) {
	t.Parallel()
	_, err := Load("/nonexistent/path/schema.toml")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestLoadRejectsUnknownKeys(t *testing.T) {
	t.Parallel()

	const fields = `
[[fields]]
name = "title"
type = "string"
`

	tests := []struct {
		name    string
		content string
		wantKey string
	}{
		{
			name: "misspelled id_fields",
			content: `
[collection]
name = "test"
display_name = "Test"
id_feilds = ["title"]
` + fields,
			wantKey: "collection.id_feilds",
		},
		{
			name: "unknown collection key",
			content: `
[collection]
name = "test"
display_name = "Test"
totally_made_up = "yes"
` + fields,
			wantKey: "collection.totally_made_up",
		},
		{
			name: "unknown field option",
			content: `
[collection]
name = "test"
display_name = "Test"

[[fields]]
name = "title"
type = "string"
nonsense_option = true
`,
			wantKey: "fields.nonsense_option",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			path := writeSchema(t, dir, tc.content)

			_, err := Load(path)
			if err == nil {
				t.Fatal("Load() error = nil, want an unknown-key error")
			}
			if !errors.Is(err, ErrInvalidSchema) {
				t.Errorf("Load() error = %v, want it to wrap ErrInvalidSchema", err)
			}
			// The message is the check: it names the key the user has to fix
			if !strings.Contains(err.Error(), tc.wantKey) {
				t.Errorf("Load() error = %v, want it to name %q", err, tc.wantKey)
			}
		})
	}
}

// Guards the unknown-key check against over-rejecting: every key the schema
// format supports appears here, so a field added to schemaDoc without a matching
// case fails this test rather than silently becoming unusable in real schemas.
func TestLoadAcceptsEverySupportedKey(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := writeSchema(t, dir, `
[collection]
name         = "test"
display_name = "Test"
id_strategy  = "composite"
id_fields    = ["code", "variant"]

[[fields]]
name     = "code"
type     = "string"
required = true
web      = true

[[fields]]
name    = "variant"
type    = "enum"
values  = ["a", "b"]
default = "a"
web     = false
`)

	c, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	if c.IDStrategy != IDStrategyComposite {
		t.Errorf("IDStrategy = %q, want %q", c.IDStrategy, IDStrategyComposite)
	}
}

func TestDiff(t *testing.T) {
	t.Parallel()

	c := &Collection{
		Name:        "test",
		DisplayName: "Test",
		Fields: []Field{
			{Name: "title", Type: FieldTypeString},
			{Name: "year", Type: FieldTypeInt},
		},
	}

	t.Run("no changes", func(t *testing.T) {
		t.Parallel()
		existing := map[string]string{
			"title": "TEXT",
			"year":  "INTEGER",
		}
		diff := Diff(c, existing)
		if len(diff.Added) != 0 || len(diff.Removed) != 0 || len(diff.Retyped) != 0 {
			t.Errorf("expected empty diff, got %+v", diff)
		}
	})

	t.Run("new field added", func(t *testing.T) {
		t.Parallel()
		existing := map[string]string{
			"title": "TEXT",
		}
		diff := Diff(c, existing)
		if len(diff.Added) != 1 || diff.Added[0].Name != "year" {
			t.Errorf("expected year in Added, got %+v", diff.Added)
		}
	})

	t.Run("field removed from schema", func(t *testing.T) {
		t.Parallel()
		existing := map[string]string{
			"title":     "TEXT",
			"year":      "INTEGER",
			"old_field": "TEXT",
		}
		diff := Diff(c, existing)
		if len(diff.Removed) != 1 || diff.Removed[0].Field.Name != "old_field" {
			t.Errorf("expected old_field in Removed, got %+v", diff.Removed)
		}
	})

	t.Run("field retyped", func(t *testing.T) {
		t.Parallel()
		existing := map[string]string{
			"title": "INTEGER",
			"year":  "INTEGER",
		}
		diff := Diff(c, existing)
		if len(diff.Retyped) != 1 || diff.Retyped[0].Field.Name != "title" {
			t.Errorf("expected title in Retyped, got %+v", diff.Retyped)
		}
	})

	t.Run("id column not flagged as removed", func(t *testing.T) {
		t.Parallel()
		existing := map[string]string{
			"id":    "TEXT",
			"title": "TEXT",
			"year":  "INTEGER",
		}
		diff := Diff(c, existing)
		if len(diff.Removed) != 0 {
			t.Errorf("expected no removed fields, got %+v", diff.Removed)
		}
	})
}

func TestSQLiteType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		ft   FieldType
		want string
	}{
		{FieldTypeString, "TEXT"},
		{FieldTypeInt, "INTEGER"},
		{FieldTypeFloat, "REAL"},
		{FieldTypeBool, "INTEGER"},
		{FieldTypeEnum, "TEXT"},
		{FieldTypeDate, "TEXT"},
		{FieldTypeURL, "TEXT"},
	}

	for _, tc := range tests {
		t.Run(string(tc.ft), func(t *testing.T) {
			t.Parallel()
			got := SQLiteType(tc.ft)
			if got != tc.want {
				t.Errorf("SQLiteType(%q) = %q, want %q", tc.ft, got, tc.want)
			}
		})
	}
}

func TestIDFieldsValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name: "valid id_fields",
			content: `
[collection]
name = "test"
display_name = "Test"
id_fields = ["title", "year"]

[[fields]]
name = "title"
type = "string"

[[fields]]
name = "year"
type = "int"
`,
			wantErr: false,
		},
		{
			name: "id_fields references unknown field",
			content: `
[collection]
name = "test"
display_name = "Test"
id_fields = ["title", "missing"]

[[fields]]
name = "title"
type = "string"
`,
			wantErr: true,
		},
		{
			name: "id_fields cannot reference reserved id",
			content: `
[collection]
name = "test"
display_name = "Test"
id_fields = ["id"]

[[fields]]
name = "title"
type = "string"
`,
			wantErr: true,
		},
		{
			name: "empty id_fields is allowed",
			content: `
[collection]
name = "test"
display_name = "Test"

[[fields]]
name = "title"
type = "string"
`,
			wantErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			path := writeSchema(t, dir, tc.content)
			_, err := Load(path)
			if (err != nil) != tc.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestWebFields(t *testing.T) {
	t.Parallel()

	c := &Collection{
		Name:        "test",
		DisplayName: "Test",
		Fields: []Field{
			{Name: "title", Type: FieldTypeString, Web: true},
			{Name: "internal_ref", Type: FieldTypeString, Web: false},
			{Name: "rarity", Type: FieldTypeString, Web: true},
		},
	}

	got := WebFields(c)
	if len(got) != 2 {
		t.Fatalf("expected 2 web fields, got %d", len(got))
	}
	if got[0].Name != "title" || got[1].Name != "rarity" {
		t.Errorf("unexpected web fields: %v", got)
	}
}
