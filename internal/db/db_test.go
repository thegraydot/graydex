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

func TestInitialise(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	c := testCollection()

	if err := Initialise(db, c); err != nil {
		t.Fatalf("Initialise: %v", err)
	}

	cols, err := tableColumns(db, c.Name)
	if err != nil {
		t.Fatalf("tableColumns: %v", err)
	}

	for _, name := range []string{"id", "title", "year", "price"} {
		if _, ok := cols[name]; !ok {
			t.Errorf("expected column %q not found in table", name)
		}
	}
}

func TestInitialiseIdempotent(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	c := testCollection()

	if err := Initialise(db, c); err != nil {
		t.Fatalf("first Initialise: %v", err)
	}
	if err := Initialise(db, c); err != nil {
		t.Fatalf("second Initialise: %v", err)
	}
}

func TestMigrateAddsColumn(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	c := testCollection()

	if err := Initialise(db, c); err != nil {
		t.Fatalf("Initialise: %v", err)
	}

	c.Fields = append(c.Fields, schema.Field{Name: "publisher", Type: schema.FieldTypeString})

	if err := Initialise(db, c); err != nil {
		t.Fatalf("Initialise after schema change: %v", err)
	}

	cols, err := tableColumns(db, c.Name)
	if err != nil {
		t.Fatalf("tableColumns: %v", err)
	}
	if _, ok := cols["publisher"]; !ok {
		t.Error("expected publisher column after migration")
	}
}

func TestMigrateBreakingChange(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	c := testCollection()

	if err := Initialise(db, c); err != nil {
		t.Fatalf("Initialise: %v", err)
	}

	c.Fields[1].Type = schema.FieldTypeString

	if err := Initialise(db, c); err == nil {
		t.Fatal("expected error for breaking type change, got nil")
	}
}

func TestNewID(t *testing.T) {
	t.Parallel()

	id := NewID()
	parts := strings.Split(id, "-")
	if len(parts) != 5 {
		t.Errorf("expected 5 UUID parts, got %d: %q", len(parts), id)
	}
	if len(id) != 36 {
		t.Errorf("expected UUID length 36, got %d: %q", len(id), id)
	}

	// Verify uniqueness
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		uid := NewID()
		if ids[uid] {
			t.Fatalf("duplicate UUID generated: %q", uid)
		}
		ids[uid] = true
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
	db := openTestDB(t)
	c := testCollection()

	if err := Initialise(db, c); err != nil {
		t.Fatalf("Initialise: %v", err)
	}

	rows := []map[string]any{
		{"title": "Action Comics", "year": int64(1938)},
		{"title": "Detective Comics", "year": int64(1937)},
		{"title": "Superman", "year": int64(1939)},
	}

	if err := InsertBatch(db, c.Name, rows); err != nil {
		t.Fatalf("InsertBatch: %v", err)
	}

	got, err := QueryAll(db, c.Name)
	if err != nil {
		t.Fatalf("QueryAll: %v", err)
	}
	if len(got) != 3 {
		t.Errorf("expected 3 rows after batch insert, got %d", len(got))
	}

	// Each inserted row should have been assigned a UUID
	for _, row := range got {
		id, ok := row["id"].(string)
		if !ok || len(id) != 36 {
			t.Errorf("expected UUID id, got %v", row["id"])
		}
	}
}

func TestInsertBatchRollback(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	c := testCollection()

	if err := Initialise(db, c); err != nil {
		t.Fatalf("Initialise: %v", err)
	}

	// Seed one valid row so we can confirm the batch does not commit on failure
	insertOne(t, db, c.Name, map[string]any{"title": "Existing"})

	// Second row references a column that does not exist, forcing a failure
	rows := []map[string]any{
		{"title": "Valid One"},
		{"nonexistent_column": "boom"},
		{"title": "Valid Two"},
	}

	if err := InsertBatch(db, c.Name, rows); err == nil {
		t.Fatal("expected InsertBatch to fail on bad column, got nil")
	}

	// Only the seeded row should remain; the batch must have rolled back entirely
	got, err := QueryAll(db, c.Name)
	if err != nil {
		t.Fatalf("QueryAll: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("expected 1 row after rollback (only the seed), got %d", len(got))
	}
}

func TestDeterministicIDStable(t *testing.T) {
	t.Parallel()

	id1 := DeterministicID("cards", []string{"Illidan", "Dark Portal"})
	id2 := DeterministicID("cards", []string{"Illidan", "Dark Portal"})

	if id1 != id2 {
		t.Errorf("expected stable id, got %q then %q", id1, id2)
	}
	if len(id1) != 36 {
		t.Errorf("expected 36 char UUID, got %d: %q", len(id1), id1)
	}
}

func TestDeterministicIDDistinctOnInput(t *testing.T) {
	t.Parallel()

	a := DeterministicID("cards", []string{"Illidan", "Dark Portal"})
	b := DeterministicID("cards", []string{"Ragnaros", "Heroes"})

	if a == b {
		t.Errorf("expected distinct ids for distinct inputs, both got %q", a)
	}
}

func TestDeterministicIDDistinctAcrossCollections(t *testing.T) {
	t.Parallel()

	a := DeterministicID("cards", []string{"Illidan", "Dark Portal"})
	b := DeterministicID("comics", []string{"Illidan", "Dark Portal"})

	if a == b {
		t.Errorf("expected different ids across collections, both got %q", a)
	}
}

func TestDeterministicIDVersionAndVariant(t *testing.T) {
	t.Parallel()

	id := DeterministicID("cards", []string{"a", "b"})
	// Version nibble is at position 14 (after second dash group) and must be '5'
	if id[14] != '5' {
		t.Errorf("expected UUID v5 (char 14 = '5'), got %q in %q", id[14], id)
	}
	// Variant high bits at position 19 must be one of 8, 9, a, b
	switch id[19] {
	case '8', '9', 'a', 'b':
	default:
		t.Errorf("expected variant char (8/9/a/b) at position 19, got %q in %q", id[19], id)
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

	ok, err := Exists(db, c.Name, id)
	if err != nil {
		t.Fatalf("Exists: %v", err)
	}
	if !ok {
		t.Error("expected Exists to return true for inserted id")
	}

	ok, err = Exists(db, c.Name, "00000000-0000-0000-0000-000000000000")
	if err != nil {
		t.Fatalf("Exists missing id: %v", err)
	}
	if ok {
		t.Error("expected Exists to return false for non-existent id")
	}
}

func TestInsertBatchRespectsPresetID(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	c := testCollection()

	if err := Initialise(db, c); err != nil {
		t.Fatalf("Initialise: %v", err)
	}

	presetID := "11111111-2222-5333-8444-555555555555"
	row := map[string]any{
		"id":    presetID,
		"title": "preset",
	}
	if err := InsertBatch(db, c.Name, []map[string]any{row}); err != nil {
		t.Fatalf("InsertBatch: %v", err)
	}

	// A preset id in the values map must be used unchanged, not overwritten.
	if row["id"] != presetID {
		t.Errorf("expected id %q to be preserved, got %q", presetID, row["id"])
	}

	ok, err := Exists(db, c.Name, presetID)
	if err != nil {
		t.Fatalf("Exists: %v", err)
	}
	if !ok {
		t.Errorf("expected row with preset id %q to exist", presetID)
	}
}
