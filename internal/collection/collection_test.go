package collection

import (
	"errors"
	"testing"

	"github.com/thegraydot/graydex/internal/schema"
)

func TestCoerceValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		field   schema.Field
		input   string
		want    any
		wantErr bool
	}{
		{
			name:  "string value",
			field: schema.Field{Name: "title", Type: schema.FieldTypeString},
			input: "Action Comics",
			want:  "Action Comics",
		},
		{
			name:  "int value",
			field: schema.Field{Name: "issue", Type: schema.FieldTypeInt},
			input: "42",
			want:  int64(42),
		},
		{
			name:    "invalid int",
			field:   schema.Field{Name: "issue", Type: schema.FieldTypeInt},
			input:   "notanumber",
			wantErr: true,
		},
		{
			name:  "float value",
			field: schema.Field{Name: "price", Type: schema.FieldTypeFloat},
			input: "12.50",
			want:  12.50,
		},
		{
			name:  "bool true variants",
			field: schema.Field{Name: "foil", Type: schema.FieldTypeBool},
			input: "yes",
			want:  true,
		},
		{
			name:  "bool false variant",
			field: schema.Field{Name: "foil", Type: schema.FieldTypeBool},
			input: "0",
			want:  false,
		},
		{
			name:    "invalid bool",
			field:   schema.Field{Name: "foil", Type: schema.FieldTypeBool},
			input:   "maybe",
			wantErr: true,
		},
		{
			name:  "date YYYY-MM-DD",
			field: schema.Field{Name: "purchased", Type: schema.FieldTypeDate},
			input: "2024-03-15",
			want:  "2024-03-15",
		},
		{
			name:    "invalid date",
			field:   schema.Field{Name: "purchased", Type: schema.FieldTypeDate},
			input:   "not-a-date",
			wantErr: true,
		},
		{
			name:  "valid enum",
			field: schema.Field{Name: "rarity", Type: schema.FieldTypeEnum, Values: []string{"Common", "Rare", "Epic"}},
			input: "rare",
			want:  "Rare",
		},
		{
			name:    "invalid enum",
			field:   schema.Field{Name: "rarity", Type: schema.FieldTypeEnum, Values: []string{"Common", "Rare"}},
			input:   "Legendary",
			wantErr: true,
		},
		{
			name:  "url value",
			field: schema.Field{Name: "link", Type: schema.FieldTypeURL},
			input: "https://example.com",
			want:  "https://example.com",
		},
		{
			name:    "required empty",
			field:   schema.Field{Name: "title", Type: schema.FieldTypeString, Required: true},
			input:   "",
			wantErr: true,
		},
		{
			name:  "optional empty returns nil",
			field: schema.Field{Name: "title", Type: schema.FieldTypeString},
			input: "",
			want:  nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := CoerceValue(tc.field, tc.input)
			if tc.wantErr {
				if err == nil {
					t.Errorf("CoerceValue() expected error, got nil")
				}
				var ve *ValidationError
				if !errors.As(err, &ve) || ve.Field != tc.field.Name {
					t.Errorf("CoerceValue() expected a ValidationError for %q, got %v", tc.field.Name, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("CoerceValue() unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("CoerceValue() = %v (%T), want %v (%T)", got, got, tc.want, tc.want)
			}
		})
	}
}

func TestIDKeyParts(t *testing.T) {
	t.Parallel()

	c := &schema.Collection{
		Name:        "cards",
		DisplayName: "Cards",
		Fields: []schema.Field{
			{Name: "set_name", Type: schema.FieldTypeString},
			{Name: "card_name", Type: schema.FieldTypeString},
			{Name: "foil", Type: schema.FieldTypeBool},
		},
	}

	values := map[string]any{
		"set_name":  "Heroes",
		"card_name": "Illidan",
		"foil":      true,
	}

	t.Run("parts in schema order regardless of id_fields order", func(t *testing.T) {
		t.Parallel()
		got := IDKeyParts(c, []string{"card_name", "set_name"}, values)
		want := []string{"Heroes", "Illidan"}
		if len(got) != len(want) {
			t.Fatalf("expected %d parts, got %d: %v", len(want), len(got), got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("part %d: got %q, want %q", i, got[i], want[i])
			}
		}
	})

	t.Run("missing value becomes empty string", func(t *testing.T) {
		t.Parallel()
		got := IDKeyParts(c, []string{"card_name", "foil"}, map[string]any{"card_name": "Illidan"})
		want := []string{"Illidan", ""}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("part %d: got %q, want %q", i, got[i], want[i])
			}
		}
	})

	t.Run("empty id_fields returns nil", func(t *testing.T) {
		t.Parallel()
		got := IDKeyParts(c, nil, values)
		if got != nil {
			t.Errorf("expected nil for empty id_fields, got %v", got)
		}
	})
}

func TestCompositeID(t *testing.T) {
	t.Parallel()

	values := map[string]any{
		"set_name":    "AZEROTH",
		"card_number": "001",
		"treatment":   "orig",
		"grader":      "Raw",
	}

	t.Run("joins declared order with underscore", func(t *testing.T) {
		t.Parallel()
		got := CompositeID([]string{"set_name", "card_number", "treatment"}, values)
		if got != "AZEROTH_001_orig" {
			t.Errorf("got %q, want %q", got, "AZEROTH_001_orig")
		}
	})

	t.Run("order follows id_fields, not the map", func(t *testing.T) {
		t.Parallel()
		got := CompositeID([]string{"treatment", "card_number", "set_name"}, values)
		if got != "orig_001_AZEROTH" {
			t.Errorf("got %q, want %q", got, "orig_001_AZEROTH")
		}
	})

	t.Run("missing value becomes empty segment", func(t *testing.T) {
		t.Parallel()
		got := CompositeID([]string{"set_name", "card_number", "grade"}, values)
		if got != "AZEROTH_001_" {
			t.Errorf("got %q, want %q", got, "AZEROTH_001_")
		}
	})
}

func TestResolveIDFields(t *testing.T) {
	t.Parallel()

	c := &schema.Collection{IDFields: []string{"a", "b"}}

	if got := ResolveIDFields(c, nil); len(got) != 2 || got[0] != "a" {
		t.Errorf("expected schema id_fields when no override, got %v", got)
	}
	if got := ResolveIDFields(c, []string{"x"}); len(got) != 1 || got[0] != "x" {
		t.Errorf("expected override to take precedence, got %v", got)
	}
}

func TestValidateIDFields(t *testing.T) {
	t.Parallel()

	c := &schema.Collection{
		Fields: []schema.Field{
			{Name: "title", Type: schema.FieldTypeString},
			{Name: "year", Type: schema.FieldTypeInt},
		},
	}

	if err := ValidateIDFields(c, []string{"title"}); err != nil {
		t.Errorf("expected nil for valid id_fields, got %v", err)
	}
	if err := ValidateIDFields(c, []string{"missing"}); err == nil {
		t.Error("expected error for unknown field")
	}
	if err := ValidateIDFields(c, []string{"id"}); err == nil {
		t.Error("expected error when referencing reserved id column")
	}
}
