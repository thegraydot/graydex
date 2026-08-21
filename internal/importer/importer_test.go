package importer

import (
	"strings"
	"testing"

	"github.com/thegraydot/graydex/internal/schema"
)

func testSchema() *schema.Collection {
	return &schema.Collection{
		Name:        "cards",
		DisplayName: "Cards",
		Fields: []schema.Field{
			{Name: "card_name", Type: schema.FieldTypeString, Required: true, Web: true},
			{Name: "set_name", Type: schema.FieldTypeString, Required: true, Web: true},
			{Name: "rarity", Type: schema.FieldTypeEnum, Values: []string{"Common", "Uncommon", "Rare"}, Web: true},
			{Name: "quantity", Type: schema.FieldTypeInt},
			{Name: "foil", Type: schema.FieldTypeBool, Default: false},
		},
	}
}

func TestDetectFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		path string
		want Format
	}{
		{"cards.csv", FormatCSV},
		{"cards.json", FormatJSON},
		{"cards.JSON", FormatJSON},
		{"cards.txt", FormatCSV},
		{"cards", FormatCSV},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			t.Parallel()
			if got := DetectFormat(tc.path); got != tc.want {
				t.Errorf("DetectFormat(%q) = %q, want %q", tc.path, got, tc.want)
			}
		})
	}
}

func TestParseCSVWithHeader(t *testing.T) {
	t.Parallel()

	csv := `card_name,set_name,rarity,quantity,foil
Illidan,Dark Portal,Rare,1,true
Holy Light,Heroes,Common,4,false
`
	result, err := Parse(strings.NewReader(csv), testSchema(), Options{Format: FormatCSV, HasHeader: WithHeader})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !result.Valid() {
		t.Fatalf("expected valid result, got errors: %v", result.Errors)
	}
	if len(result.Rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(result.Rows))
	}
	if result.Rows[0]["card_name"] != "Illidan" {
		t.Errorf("expected card_name 'Illidan', got %v", result.Rows[0]["card_name"])
	}
	if result.Rows[0]["foil"] != true {
		t.Errorf("expected foil true, got %v", result.Rows[0]["foil"])
	}
}

func TestParseCSVWithoutHeader(t *testing.T) {
	t.Parallel()

	csv := `Ragnaros,Heroes,Rare,1,false
Arcane Missiles,Heroes,Common,3,false
`
	result, err := Parse(strings.NewReader(csv), testSchema(), Options{Format: FormatCSV, HasHeader: WithoutHeader})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !result.Valid() {
		t.Fatalf("expected valid result, got errors: %v", result.Errors)
	}
	if len(result.Rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(result.Rows))
	}
	if result.Rows[0]["card_name"] != "Ragnaros" {
		t.Errorf("expected card_name 'Ragnaros', got %v", result.Rows[0]["card_name"])
	}
}

func TestParseJSON(t *testing.T) {
	t.Parallel()

	jsonInput := `[
	  {"card_name": "Illidan", "set_name": "Dark Portal", "rarity": "Rare", "quantity": 1, "foil": true},
	  {"card_name": "Holy Light", "set_name": "Heroes", "rarity": "Common", "quantity": 4, "foil": false}
	]`

	result, err := Parse(strings.NewReader(jsonInput), testSchema(), Options{Format: FormatJSON})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !result.Valid() {
		t.Fatalf("expected valid result, got errors: %v", result.Errors)
	}
	if len(result.Rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(result.Rows))
	}
	if result.Rows[0]["card_name"] != "Illidan" {
		t.Errorf("expected card_name 'Illidan', got %v", result.Rows[0]["card_name"])
	}
	if result.Rows[0]["quantity"] != int64(1) {
		t.Errorf("expected quantity int64(1), got %v (%T)", result.Rows[0]["quantity"], result.Rows[0]["quantity"])
	}
	if result.Rows[0]["foil"] != true {
		t.Errorf("expected foil true, got %v", result.Rows[0]["foil"])
	}
}

func TestParseJSONNullBecomesAbsent(t *testing.T) {
	t.Parallel()

	jsonInput := `[{"card_name": "Illidan", "set_name": "Dark Portal", "quantity": null}]`

	result, err := Parse(strings.NewReader(jsonInput), testSchema(), Options{Format: FormatJSON})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !result.Valid() {
		t.Fatalf("expected valid result, got errors: %v", result.Errors)
	}
	if _, present := result.Rows[0]["quantity"]; present {
		t.Error("null quantity should be treated as absent, not stored")
	}
}

func TestParseJSONMissingRequiredAborts(t *testing.T) {
	t.Parallel()

	jsonInput := `[{"card_name": "Illidan"}]`

	result, err := Parse(strings.NewReader(jsonInput), testSchema(), Options{Format: FormatJSON})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if result.Valid() {
		t.Fatal("expected invalid result for missing required set_name")
	}
	if len(result.Rows) != 0 {
		t.Errorf("expected no rows when validation fails, got %d", len(result.Rows))
	}
}

func TestParseJSONNotAnArray(t *testing.T) {
	t.Parallel()

	jsonInput := `{"card_name": "Illidan"}`

	_, err := Parse(strings.NewReader(jsonInput), testSchema(), Options{Format: FormatJSON})
	if err == nil {
		t.Fatal("expected error when JSON is an object rather than an array")
	}
}

func TestParseAbortsOnAnyError(t *testing.T) {
	t.Parallel()

	csv := `card_name,set_name,rarity
Illidan,Dark Portal,Rare
Holy Light,,Common
Ragnaros,Heroes,Rare
`
	result, err := Parse(strings.NewReader(csv), testSchema(), Options{Format: FormatCSV, HasHeader: WithHeader})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if result.Valid() {
		t.Fatal("expected result to be invalid due to one bad row")
	}
	if len(result.Rows) != 0 {
		t.Errorf("expected no rows when validation fails, got %d", len(result.Rows))
	}
	if len(result.Errors) != 1 {
		t.Errorf("expected 1 error, got %d", len(result.Errors))
	}
	if result.Errors[0].Row != 3 {
		t.Errorf("expected error on row 3, got row %d", result.Errors[0].Row)
	}
}

func TestParseReportsAllErrors(t *testing.T) {
	t.Parallel()

	csv := `card_name,set_name,rarity
Illidan,Dark Portal,Legendary
Holy Light,,Common
`
	result, err := Parse(strings.NewReader(csv), testSchema(), Options{Format: FormatCSV, HasHeader: WithHeader})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if result.Valid() {
		t.Fatal("expected invalid result")
	}
	if len(result.Errors) != 2 {
		t.Errorf("expected 2 errors, got %d", len(result.Errors))
	}
}

func TestParseUnknownColumnsIgnored(t *testing.T) {
	t.Parallel()

	csv := `card_name,set_name,rarity,unknown_column
Illidan,Dark Portal,Rare,ignored_value
`
	result, err := Parse(strings.NewReader(csv), testSchema(), Options{Format: FormatCSV, HasHeader: WithHeader})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !result.Valid() {
		t.Fatalf("expected valid result, got errors: %v", result.Errors)
	}
	if _, ok := result.Rows[0]["unknown_column"]; ok {
		t.Error("unknown column should not be in parsed values")
	}
}

func TestNormaliseHeaders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{name: "spaces to underscores", input: []string{"Card Name", "Set Name"}, want: []string{"card_name", "set_name"}},
		{name: "uppercase and trim", input: []string{"RARITY", "  foil  "}, want: []string{"rarity", "foil"}},
		{name: "already normalised", input: []string{"card_name"}, want: []string{"card_name"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := normaliseHeaders(tc.input)
			for i, w := range tc.want {
				if got[i] != w {
					t.Errorf("normaliseHeaders(%v)[%d] = %q, want %q", tc.input, i, got[i], w)
				}
			}
		})
	}
}

func TestDetectHeader(t *testing.T) {
	t.Parallel()

	c := testSchema()

	t.Run("detects no header", func(t *testing.T) {
		t.Parallel()
		content := "Illidan,Dark Portal,Rare\nRagnaros,Heroes,Epic\n"
		got, err := DetectHeader(strings.NewReader(content), c)
		if err != nil {
			t.Fatalf("DetectHeader: %v", err)
		}
		if got != WithoutHeader {
			t.Errorf("expected WithoutHeader, got %v", got)
		}
	})

	t.Run("detects header row with matching fields", func(t *testing.T) {
		t.Parallel()
		content := "card_name,set_name,rarity\nIllidan,Dark Portal,Rare\n"
		got, err := DetectHeader(strings.NewReader(content), c)
		if err != nil {
			t.Fatalf("DetectHeader: %v", err)
		}
		if got != WithHeader {
			t.Errorf("expected WithHeader, got %v", got)
		}
	})
}
