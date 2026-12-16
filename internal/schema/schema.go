// Package schema loads and validates collection schema definitions from TOML files.
package schema

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

// FieldType represents the data type of a collection field.
type FieldType string

const (
	FieldTypeString FieldType = "string"
	FieldTypeInt    FieldType = "int"
	FieldTypeFloat  FieldType = "float"
	FieldTypeBool   FieldType = "bool"
	FieldTypeEnum   FieldType = "enum"
	FieldTypeDate   FieldType = "date"
	FieldTypeURL    FieldType = "url"
)

var validFieldTypes = map[FieldType]bool{
	FieldTypeString: true,
	FieldTypeInt:    true,
	FieldTypeFloat:  true,
	FieldTypeBool:   true,
	FieldTypeEnum:   true,
	FieldTypeDate:   true,
	FieldTypeURL:    true,
}

// ErrSchemaNotFound is returned when a schema file does not exist.
var ErrSchemaNotFound = errors.New("schema not found")

// ErrInvalidSchema is returned when a schema file fails validation.
var ErrInvalidSchema = errors.New("invalid schema")

// ID generation strategies for deriving a row's id from its id_fields.
const (
	// IDStrategyHash derives a deterministic UUIDv5 by hashing the id_fields
	// values. This is the default when id_strategy is unset.
	IDStrategyHash = "hash"
	// IDStrategyComposite joins the id_fields values (in declared order) with
	// "_" to form a readable key, e.g. "AZEROTH_001_orig", then hashes that key
	// into a deterministic UUIDv5. The stored id is a UUID; the composite string
	// is only the hash input, so it is fully regenerable from the same fields.
	IDStrategyComposite = "composite"
)

// Field describes a single user-defined column in a collection.
type Field struct {
	Name     string    `toml:"name"`
	Type     FieldType `toml:"type"`
	Required bool      `toml:"required"`
	Web      bool      `toml:"web"`
	Default  any       `toml:"default"`
	Values   []string  `toml:"values"`
}

// Collection holds the full schema definition for a named collection.
type Collection struct {
	Name        string
	DisplayName string
	IDFields    []string
	IDStrategy  string
	Fields      []Field
}

// schemaDoc mirrors the on-disk TOML layout, where collection metadata lives
// under a [collection] table and fields are top-level [[fields]] entries.
type schemaDoc struct {
	Collection struct {
		Name        string   `toml:"name"`
		DisplayName string   `toml:"display_name"`
		IDFields    []string `toml:"id_fields"`
		IDStrategy  string   `toml:"id_strategy"`
	} `toml:"collection"`
	Fields []Field `toml:"fields"`
}

// FieldChange describes a detected difference between a schema and a live DB table.
type FieldChange struct {
	Field  Field
	Reason string
}

// SchemaDiff holds the result of comparing a schema against existing DB columns.
type SchemaDiff struct {
	Added   []Field
	Removed []FieldChange
	Retyped []FieldChange
}

// Load reads and parses a schema TOML file at the given path.
func Load(path string) (*Collection, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("%w: %q", ErrSchemaNotFound, path)
	}

	var doc schemaDoc
	md, err := toml.DecodeFile(path, &doc)
	if err != nil {
		return nil, fmt.Errorf("decoding schema: %w", err)
	}

	// A key the decoder did not recognise is almost always a typo, and silently
	// ignoring it loses data in a way that surfaces much later. A misspelled
	// id_fields is the motivating case: the schema still loads, ids fall back to
	// random UUIDs, and every re-import duplicates the whole file.
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, 0, len(undecoded))
		for _, k := range undecoded {
			keys = append(keys, strconv.Quote(k.String()))
		}
		return nil, fmt.Errorf("%w: unknown key(s): %s", ErrInvalidSchema, strings.Join(keys, ", "))
	}

	c := Collection{
		Name:        doc.Collection.Name,
		DisplayName: doc.Collection.DisplayName,
		IDFields:    doc.Collection.IDFields,
		IDStrategy:  doc.Collection.IDStrategy,
		Fields:      doc.Fields,
	}

	if err := validate(&c); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidSchema, err)
	}

	return &c, nil
}

// LoadFromDir reads a schema from the standard location inside a collection directory.
func LoadFromDir(dir string) (*Collection, error) {
	return Load(filepath.Join(dir, "schema.toml"))
}

// WebFields returns the fields marked for inclusion in the web export, in schema order.
func WebFields(c *Collection) []Field {
	var fields []Field
	for _, f := range c.Fields {
		if f.Web {
			fields = append(fields, f)
		}
	}
	return fields
}

// validate checks that a parsed Collection is internally consistent.
func validate(c *Collection) error {
	if c.Name == "" {
		return errors.New("collection name is required")
	}
	if c.DisplayName == "" {
		return errors.New("collection display_name is required")
	}

	switch c.IDStrategy {
	case "", IDStrategyHash, IDStrategyComposite:
	default:
		return fmt.Errorf("unknown id_strategy %q (want %q or %q)", c.IDStrategy, IDStrategyHash, IDStrategyComposite)
	}
	if c.IDStrategy == IDStrategyComposite && len(c.IDFields) == 0 {
		return fmt.Errorf("id_strategy %q requires id_fields", IDStrategyComposite)
	}

	names := make(map[string]bool)
	for i, f := range c.Fields {
		if f.Name == "" {
			return fmt.Errorf("field %d: name is required", i)
		}
		if f.Name == "id" {
			return fmt.Errorf("field %q: name is reserved", f.Name)
		}
		if names[f.Name] {
			return fmt.Errorf("field %q: duplicate name", f.Name)
		}
		names[f.Name] = true

		if !validFieldTypes[f.Type] {
			return fmt.Errorf("field %q: unknown type %q", f.Name, f.Type)
		}
		if f.Type == FieldTypeEnum && len(f.Values) == 0 {
			return fmt.Errorf("field %q: enum type requires at least one value", f.Name)
		}
		if f.Type != FieldTypeEnum && len(f.Values) > 0 {
			return fmt.Errorf("field %q: values are only valid for enum type", f.Name)
		}
	}

	for _, idField := range c.IDFields {
		if idField == "id" {
			return errors.New("id_fields cannot reference the reserved id column")
		}
		if !names[idField] {
			return fmt.Errorf("id_fields references unknown field %q", idField)
		}
	}

	return nil
}

// Diff compares schema fields against a set of existing DB column names and types,
// returning what has been added, removed, or retyped.
func Diff(c *Collection, existingColumns map[string]string) SchemaDiff {
	var diff SchemaDiff

	schemaFields := make(map[string]Field)
	for _, f := range c.Fields {
		schemaFields[f.Name] = f
	}

	for _, f := range c.Fields {
		if _, exists := existingColumns[f.Name]; !exists {
			diff.Added = append(diff.Added, f)
		} else if existingColumns[f.Name] != sqliteType(f.Type) {
			diff.Retyped = append(diff.Retyped, FieldChange{
				Field:  f,
				Reason: fmt.Sprintf("schema type %q maps to %q but column is %q", f.Type, sqliteType(f.Type), existingColumns[f.Name]),
			})
		}
	}

	for col := range existingColumns {
		if col == "id" {
			continue
		}
		if _, exists := schemaFields[col]; !exists {
			diff.Removed = append(diff.Removed, FieldChange{
				Field:  Field{Name: col},
				Reason: "present in database but not in schema",
			})
		}
	}

	return diff
}

// HasBreakingChanges reports whether a diff contains retype changes that require manual intervention.
func HasBreakingChanges(d SchemaDiff) bool {
	return len(d.Retyped) > 0
}

// sqliteType returns the SQLite column type string for a given FieldType.
func sqliteType(ft FieldType) string {
	switch ft {
	case FieldTypeInt:
		return "INTEGER"
	case FieldTypeFloat:
		return "REAL"
	case FieldTypeBool:
		return "INTEGER"
	default:
		return "TEXT"
	}
}

// SQLiteType returns the SQLite column type for use outside this package.
func SQLiteType(ft FieldType) string {
	return sqliteType(ft)
}
