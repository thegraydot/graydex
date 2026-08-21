package db

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thegraydot/graydex/internal/schema"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func testCollection() *schema.Collection {
	return &schema.Collection{
		Name:        "test_items",
		DisplayName: "Test Items",
		Fields: []schema.Field{
			{Name: "title", Type: schema.FieldTypeString, Required: true, Web: true},
			{Name: "year", Type: schema.FieldTypeInt, Web: true},
			{Name: "price", Type: schema.FieldTypeFloat},
		},
	}
}

// retypeField changes a field's declared type, standing in for a user editing
// the type in schema.toml after the table already exists.
func retypeField(t *testing.T, c *schema.Collection, name string, typ schema.FieldType) {
	t.Helper()
	for i := range c.Fields {
		if c.Fields[i].Name == name {
			c.Fields[i].Type = typ
			return
		}
	}
	t.Fatalf("retypeField: no field named %q", name)
}

// insertOne seeds a single row via InsertBatch and returns its generated id.
// InsertBatch assigns the id into the values map in place, so it can be read
// back out afterwards.
func insertOne(t *testing.T, db *sql.DB, table string, values map[string]any) string {
	t.Helper()
	if err := InsertBatch(db, table, []map[string]any{values}); err != nil {
		t.Fatalf("insertOne: %v", err)
	}
	id, _ := values["id"].(string)
	return id
}

func TestOpen(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	if err := db.Ping(); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

// TestInitialise runs Initialise twice, applying mutate to the schema in between,
// so every case also proves that re-running against an existing table is safe.
func TestInitialise(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		mutate   func(*testing.T, *schema.Collection)
		wantErr  bool
		wantCols []string
	}{
		{
			name:     "unchanged schema is idempotent",
			wantCols: []string{"id", "title", "year", "price"},
		},
		{
			name: "added field becomes a column",
			mutate: func(_ *testing.T, c *schema.Collection) {
				c.Fields = append(c.Fields, schema.Field{Name: "publisher", Type: schema.FieldTypeString})
			},
			wantCols: []string{"id", "title", "year", "price", "publisher"},
		},
		{
			name: "changed field type is rejected",
			mutate: func(t *testing.T, c *schema.Collection) {
				retypeField(t, c, "year", schema.FieldTypeString)
			},
			wantErr: true,
		},
		{
			// Dropping a field is not a migration. The column is left in place so
			// existing data survives an edit to schema.toml.
			name: "removed field leaves its column in place",
			mutate: func(_ *testing.T, c *schema.Collection) {
				c.Fields = c.Fields[:len(c.Fields)-1]
			},
			wantCols: []string{"id", "title", "year", "price"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := openTestDB(t)
			c := testCollection()

			if err := Initialise(db, c); err != nil {
				t.Fatalf("first Initialise: %v", err)
			}
			if tc.mutate != nil {
				tc.mutate(t, c)
			}

			err := Initialise(db, c)
			if tc.wantErr {
				if err == nil {
					t.Fatal("second Initialise: expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("second Initialise: %v", err)
			}

			cols, err := tableColumns(db, c.Name)
			if err != nil {
				t.Fatalf("tableColumns: %v", err)
			}
			for _, name := range tc.wantCols {
				if _, ok := cols[name]; !ok {
					t.Errorf("expected column %q, have %v", name, cols)
				}
			}
		})
	}
}

func TestNewIDUnique(t *testing.T) {
	t.Parallel()
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := NewID()
		if ids[id] {
			t.Fatalf("duplicate UUID generated: %q", id)
		}
		ids[id] = true
	}
}

// TestIDFormat pins the UUID layout both generators emit. Position 14 holds the
// version nibble and position 19 the variant, so a change to either generator
// that broke the format would otherwise pass unnoticed.
func TestIDFormat(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		id          string
		wantVersion byte
	}{
		{name: "NewID is v4", id: NewID(), wantVersion: '4'},
		{name: "DeterministicID is v5", id: DeterministicID("cards", []string{"a", "b"}), wantVersion: '5'},
		{name: "DeterministicID with no parts is v5", id: DeterministicID("cards", nil), wantVersion: '5'},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if len(tc.id) != 36 {
				t.Fatalf("expected 36 char UUID, got %d: %q", len(tc.id), tc.id)
			}
			if parts := strings.Split(tc.id, "-"); len(parts) != 5 {
				t.Errorf("expected 5 dash-separated groups, got %d: %q", len(parts), tc.id)
			}
			if tc.id[14] != tc.wantVersion {
				t.Errorf("expected version %q at position 14, got %q in %q", tc.wantVersion, tc.id[14], tc.id)
			}
			switch tc.id[19] {
			case '8', '9', 'a', 'b':
			default:
				t.Errorf("expected variant char (8/9/a/b) at position 19, got %q in %q", tc.id[19], tc.id)
			}
		})
	}
}

func TestDeterministicID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		collectionA string
		partsA      []string
		collectionB string
		partsB      []string
		wantEqual   bool
	}{
		{
			name:        "same collection and parts are stable",
			collectionA: "cards", partsA: []string{"Illidan", "Dark Portal"},
			collectionB: "cards", partsB: []string{"Illidan", "Dark Portal"},
			wantEqual: true,
		},
		{
			name:        "different parts differ",
			collectionA: "cards", partsA: []string{"Illidan", "Dark Portal"},
			collectionB: "cards", partsB: []string{"Ragnaros", "Heroes"},
		},
		{
			name:        "same parts in different collections differ",
			collectionA: "cards", partsA: []string{"Illidan", "Dark Portal"},
			collectionB: "comics", partsB: []string{"Illidan", "Dark Portal"},
		},
		{
			// The parts are joined on a unit separator rather than concatenated, so
			// a boundary shift cannot collide. Plain concatenation would make these
			// two the same id and silently merge two distinct cards on import.
			name:        "part boundaries are unambiguous",
			collectionA: "cards", partsA: []string{"ab", "c"},
			collectionB: "cards", partsB: []string{"a", "bc"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := DeterministicID(tc.collectionA, tc.partsA)
			b := DeterministicID(tc.collectionB, tc.partsB)
			if got := a == b; got != tc.wantEqual {
				t.Errorf("DeterministicID equality = %v, want %v (%q vs %q)", got, tc.wantEqual, a, b)
			}
		})
	}
}

func TestQueryAll(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	c := testCollection()

	if err := Initialise(db, c); err != nil {
		t.Fatalf("Initialise: %v", err)
	}

	id := insertOne(t, db, c.Name, map[string]any{
		"title": "Action Comics",
		"year":  int64(1938),
	})
	if len(id) != 36 {
		t.Errorf("expected UUID, got %q", id)
	}

	rows, err := QueryAll(db, c.Name)
	if err != nil {
		t.Fatalf("QueryAll: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
	if rows[0]["title"] != "Action Comics" {
		t.Errorf("expected title 'Action Comics', got %v", rows[0]["title"])
	}
}

func TestInsertBatch(t *testing.T) {
	t.Parallel()
	const presetID = "11111111-2222-5333-8444-555555555555"
	tests := []struct {
		name     string
		seed     map[string]any
		rows     []map[string]any
		wantErr  bool
		wantRows int
		wantID   string
	}{
		{
			name: "inserts every row",
			rows: []map[string]any{
				{"title": "Action Comics", "year": int64(1938)},
				{"title": "Detective Comics", "year": int64(1937)},
				{"title": "Superman", "year": int64(1939)},
			},
			wantRows: 3,
		},
		{
			// The seeded row proves the failure rolled back the batch rather than
			// emptying the table, which would look the same at a count of zero.
			name: "a bad column rolls back the whole batch",
			seed: map[string]any{"title": "Existing"},
			rows: []map[string]any{
				{"title": "Valid One"},
				{"nonexistent_column": "boom"},
				{"title": "Valid Two"},
			},
			wantErr:  true,
			wantRows: 1,
		},
		{
			name:     "a preset id is used unchanged",
			rows:     []map[string]any{{"id": presetID, "title": "preset"}},
			wantRows: 1,
			wantID:   presetID,
		},
		{
			name:     "an empty id is replaced with a generated one",
			rows:     []map[string]any{{"id": "", "title": "blank"}},
			wantRows: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := openTestDB(t)
			c := testCollection()
			if err := Initialise(db, c); err != nil {
				t.Fatalf("Initialise: %v", err)
			}
			if tc.seed != nil {
				insertOne(t, db, c.Name, tc.seed)
			}

			err := InsertBatch(db, c.Name, tc.rows)
			if tc.wantErr && err == nil {
				t.Fatal("InsertBatch: expected an error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("InsertBatch: %v", err)
			}

			got, err := QueryAll(db, c.Name)
			if err != nil {
				t.Fatalf("QueryAll: %v", err)
			}
			if len(got) != tc.wantRows {
				t.Fatalf("expected %d row(s), got %d", tc.wantRows, len(got))
			}
			for _, row := range got {
				id, ok := row["id"].(string)
				if !ok || len(id) != 36 {
					t.Errorf("expected a UUID id, got %v", row["id"])
				}
			}
			if tc.wantID != "" && tc.rows[0]["id"] != tc.wantID {
				t.Errorf("expected id %q to be preserved, got %v", tc.wantID, tc.rows[0]["id"])
			}
		})
	}
}

func TestExists(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	c := testCollection()
	if err := Initialise(db, c); err != nil {
		t.Fatalf("Initialise: %v", err)
	}
	id := insertOne(t, db, c.Name, map[string]any{"title": "test"})

	tests := []struct {
		name string
		id   string
		want bool
	}{
		{name: "inserted id is found", id: id, want: true},
		{name: "unknown id is not found", id: "00000000-0000-0000-0000-000000000000"},
		{name: "empty id is not found", id: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := Exists(db, c.Name, tc.id)
			if err != nil {
				t.Fatalf("Exists(%q): %v", tc.id, err)
			}
			if got != tc.want {
				t.Errorf("Exists(%q) = %v, want %v", tc.id, got, tc.want)
			}
		})
	}
}
