// Package collection resolves collection paths, validates field input, and builds DB rows.
package collection

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/thegraydot/graydex/internal/schema"
)

const (
	graydexDir   = ".graydex"
	schemaFile   = "schema.toml"
	dbFileSuffix = ".db"
)

// ErrValidation is returned when a field value fails validation.
var ErrValidation = errors.New("validation error")

// Dir returns the path to a named collection directory under ~/.graydex.
func Dir(name string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolving home directory: %w", err)
	}
	return filepath.Join(home, graydexDir, name), nil
}

// SchemaPath returns the schema.toml path for a named collection.
func SchemaPath(name string) (string, error) {
	dir, err := Dir(name)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, schemaFile), nil
}

// DBPath returns the SQLite database path for a named collection.
func DBPath(name string) (string, error) {
	dir, err := Dir(name)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name+dbFileSuffix), nil
}

// RootDir returns the ~/.graydex directory path.
func RootDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolving home directory: %w", err)
	}
	return filepath.Join(home, graydexDir), nil
}

// EnsureDir creates the collection directory if it does not exist.
func EnsureDir(name string) error {
	dir, err := Dir(name)
	if err != nil {
		return err
	}
	return os.MkdirAll(dir, 0700)
}

// List returns the names of all collections that have a schema.toml in ~/.graydex.
func List() ([]string, error) {
	root, err := RootDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading graydex directory: %w", err)
	}

	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		schemaPath := filepath.Join(root, e.Name(), schemaFile)
		if _, err := os.Stat(schemaPath); err == nil {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

// CoerceValue converts a raw string input into the appropriate Go type for the given field.
func CoerceValue(f schema.Field, raw string) (any, error) {
	raw = strings.TrimSpace(raw)

	if raw == "" {
		if f.Required {
			return nil, fmt.Errorf("%w: field %q is required", ErrValidation, f.Name)
		}
		if f.Default != nil {
			return f.Default, nil
		}
		return nil, nil
	}

	switch f.Type {
	case schema.FieldTypeString, schema.FieldTypeURL:
		return raw, nil

	case schema.FieldTypeInt:
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%w: field %q expects an integer, got %q", ErrValidation, f.Name, raw)
		}
		return v, nil

	case schema.FieldTypeFloat:
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, fmt.Errorf("%w: field %q expects a number, got %q", ErrValidation, f.Name, raw)
		}
		return v, nil

	case schema.FieldTypeBool:
		switch strings.ToLower(raw) {
		case "true", "yes", "1", "y":
			return true, nil
		case "false", "no", "0", "n":
			return false, nil
		default:
			return nil, fmt.Errorf("%w: field %q expects true/false, got %q", ErrValidation, f.Name, raw)
		}

	case schema.FieldTypeDate:
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			return nil, fmt.Errorf("%w: field %q expects a date in YYYY-MM-DD format, got %q", ErrValidation, f.Name, raw)
		}
		return t.Format("2006-01-02"), nil

	case schema.FieldTypeEnum:
		for _, v := range f.Values {
			if strings.EqualFold(v, raw) {
				return v, nil
			}
		}
		return nil, fmt.Errorf("%w: field %q must be one of [%s], got %q", ErrValidation, f.Name, strings.Join(f.Values, ", "), raw)
	}

	return raw, nil
}

// IDKeyParts returns the string representations of the id_fields values from a
// row, in schema order (not the order id_fields is declared, so the result is
// independent of how the schema was written). Missing fields contribute an
// empty string so the parts remain positionally stable. The result is suitable
// for passing to db.DeterministicID.
func IDKeyParts(c *schema.Collection, idFields []string, values map[string]any) []string {
	if len(idFields) == 0 {
		return nil
	}

	wanted := make(map[string]bool, len(idFields))
	for _, name := range idFields {
		wanted[name] = true
	}

	var parts []string
	for _, f := range c.Fields {
		if !wanted[f.Name] {
			continue
		}
		v, ok := values[f.Name]
		if !ok || v == nil {
			parts = append(parts, "")
			continue
		}
		parts = append(parts, fmt.Sprintf("%v", v))
	}
	return parts
}

// CompositeID builds a human-readable id by joining the id_fields values in the
// order they are declared, separated by "_", e.g. set_name + card_number +
// treatment -> "AZEROTH_001_orig". Declaration order is used (unlike the schema
// order of IDKeyParts) so the caller controls the id layout. A missing value
// contributes an empty segment, keeping the id positionally stable.
func CompositeID(idFields []string, values map[string]any) string {
	parts := make([]string, len(idFields))
	for i, name := range idFields {
		if v, ok := values[name]; ok && v != nil {
			parts[i] = fmt.Sprintf("%v", v)
		}
	}
	return strings.Join(parts, "_")
}

// ResolveIDFields returns the effective id_fields: the override list if
// non-empty, otherwise the schema's declared id_fields.
func ResolveIDFields(c *schema.Collection, override []string) []string {
	if len(override) > 0 {
		return override
	}
	return c.IDFields
}

// ValidateIDFields checks that every name in idFields refers to a defined
// schema field. The reserved id column cannot be used as an id field.
func ValidateIDFields(c *schema.Collection, idFields []string) error {
	defined := make(map[string]bool, len(c.Fields))
	for _, f := range c.Fields {
		defined[f.Name] = true
	}
	for _, name := range idFields {
		if name == "id" {
			return fmt.Errorf("id_fields cannot reference the reserved id column")
		}
		if !defined[name] {
			return fmt.Errorf("id_fields references unknown field %q", name)
		}
	}
	return nil
}
