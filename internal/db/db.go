// Package db manages SQLite database initialisation, schema migrations, and generic CRUD operations.
package db

import (
	"crypto/rand"
	"crypto/sha1"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/thegraydot/graydex/internal/schema"
)

// Open opens or creates a SQLite database at the given path.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	// Pin to a single connection. PRAGMA foreign_keys is per-connection, so on a
	// pool it would only apply to whichever connection happened to run it; with
	// one connection it stays set for the life of the handle. It also avoids
	// SQLITE_BUSY between WAL readers and writers. graydex runs one operation at a
	// time, so serialising database access costs nothing.
	db.SetMaxOpenConns(1)

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return nil, fmt.Errorf("setting WAL mode: %w", err)
	}
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		return nil, fmt.Errorf("enabling foreign keys: %w", err)
	}
	return db, nil
}

// quoteIdent quotes a SQLite identifier (table or column name) by wrapping it in
// double quotes and doubling any embedded double quote, per SQLite's rules.
// Identifiers cannot be passed as query parameters, so they must be quoted this
// way rather than with fmt's %q verb, which uses Go backslash escaping that
// SQLite does not accept.
func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// Initialise creates the collection table if it does not exist, then applies
// any additive migrations derived from the schema diff.
func Initialise(db *sql.DB, c *schema.Collection) error {
	if err := createTable(db, c); err != nil {
		return err
	}
	return migrate(db, c)
}

// createTable creates the collection table if it does not already exist.
// The only system column is id (UUID stored as TEXT). All other columns
// are defined entirely by the user schema.
func createTable(db *sql.DB, c *schema.Collection) error {
	cols := []string{
		"id TEXT PRIMARY KEY",
	}

	for _, f := range c.Fields {
		col := fmt.Sprintf("%s %s", quoteIdent(f.Name), schema.SQLiteType(f.Type))
		if f.Required {
			col += " NOT NULL"
		}
		cols = append(cols, col)
	}

	stmt := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s (%s)",
		quoteIdent(c.Name),
		strings.Join(cols, ", "),
	)

	if _, err := db.Exec(stmt); err != nil {
		return fmt.Errorf("creating table %q: %w", c.Name, err)
	}
	return nil
}

// migrate compares the live table columns against the schema and applies additive changes.
// Breaking changes (type changes) cause an error. Removed columns are left in place.
func migrate(db *sql.DB, c *schema.Collection) error {
	existing, err := tableColumns(db, c.Name)
	if err != nil {
		return err
	}

	diff := schema.Diff(c, existing)

	if schema.HasBreakingChanges(diff) {
		var names []string
		for _, rc := range diff.Retyped {
			names = append(names, fmt.Sprintf("%q (%s)", rc.Field.Name, rc.Reason))
		}
		return fmt.Errorf(
			"schema has breaking changes that require manual intervention: %s",
			strings.Join(names, "; "),
		)
	}

	for _, f := range diff.Added {
		col := fmt.Sprintf("%s %s", quoteIdent(f.Name), schema.SQLiteType(f.Type))
		stmt := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", quoteIdent(c.Name), col)
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("adding column %q to %q: %w", f.Name, c.Name, err)
		}
	}

	return nil
}

// tableColumns returns a map of column name to SQLite type for the given table.
func tableColumns(db *sql.DB, table string) (map[string]string, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", quoteIdent(table)))
	if err != nil {
		return nil, fmt.Errorf("reading table info for %q: %w", table, err)
	}
	defer rows.Close()

	cols := make(map[string]string)
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return nil, fmt.Errorf("scanning column info: %w", err)
		}
		cols[name] = colType
	}
	return cols, rows.Err()
}

// NewID generates a new v4 UUID without external dependencies.
func NewID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant bits
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// DeterministicID returns a UUID v5 derived from the collection name and the
// supplied key parts. The collection name forms the namespace so the same key
// values in two different collections produce different ids. The same key
// values within the same collection always produce the same id, making imports
// safely re-runnable.
func DeterministicID(collectionName string, keyParts []string) string {
	namespace := namespaceFor(collectionName)
	input := strings.Join(keyParts, "\x1f") // unit separator avoids ambiguity between key boundaries

	h := sha1.New()
	h.Write(namespace[:])
	h.Write([]byte(input))
	sum := h.Sum(nil)

	var u [16]byte
	copy(u[:], sum[:16])
	u[6] = (u[6] & 0x0f) | 0x50 // version 5
	u[8] = (u[8] & 0x3f) | 0x80 // variant bits

	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		u[0:4], u[4:6], u[6:8], u[8:10], u[10:16])
}

// namespaceFor derives a stable 16-byte namespace from the collection name.
// This is itself a SHA-1 hash, giving every collection its own namespace
// without requiring a user-facing namespace concept.
func namespaceFor(collectionName string) [16]byte {
	h := sha1.Sum([]byte("graydex:" + collectionName))
	var ns [16]byte
	copy(ns[:], h[:16])
	return ns
}

// InsertBatch inserts all rows in a single transaction, rolling back and writing
// nothing if any insert fails. For each row, an id already present in the values
// map is used unchanged; otherwise a new random UUID is generated.
func InsertBatch(db *sql.DB, tableName string, rows []map[string]any) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}

	for i, values := range rows {
		if id, ok := values["id"].(string); !ok || id == "" {
			values["id"] = NewID()
		}
		stmt, args := buildInsert(tableName, values)
		if _, err := tx.Exec(stmt, args...); err != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				return fmt.Errorf("inserting row %d into %q: %w (rollback failed: %v)", i+1, tableName, err, rbErr)
			}
			return fmt.Errorf("inserting row %d into %q: %w", i+1, tableName, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}
	return nil
}

// buildInsert constructs the parameterised INSERT statement and ordered args
// for a single row of values.
func buildInsert(tableName string, values map[string]any) (string, []any) {
	cols := make([]string, 0, len(values))
	placeholders := make([]string, 0, len(values))
	args := make([]any, 0, len(values))

	for col, val := range values {
		cols = append(cols, quoteIdent(col))
		placeholders = append(placeholders, "?")
		args = append(args, val)
	}

	stmt := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		quoteIdent(tableName),
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)
	return stmt, args
}

// QueryAll returns all rows from the collection table ordered by rowid.
func QueryAll(db *sql.DB, tableName string) ([]map[string]any, error) {
	return queryFiltered(db, tableName, nil)
}

// queryFiltered returns rows matching all provided column filters.
func queryFiltered(db *sql.DB, tableName string, filters map[string]any) ([]map[string]any, error) {
	query := fmt.Sprintf("SELECT * FROM %s", quoteIdent(tableName))
	var args []any

	if len(filters) > 0 {
		clauses := make([]string, 0, len(filters))
		for col, val := range filters {
			clauses = append(clauses, fmt.Sprintf("%s = ?", quoteIdent(col)))
			args = append(args, val)
		}
		query += " WHERE " + strings.Join(clauses, " AND ")
	}

	query += " ORDER BY rowid ASC"

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying %q: %w", tableName, err)
	}
	defer rows.Close()

	return scanRows(rows)
}

// Exists reports whether a row with the given id is already present.
func Exists(db *sql.DB, tableName string, id string) (bool, error) {
	query := fmt.Sprintf("SELECT 1 FROM %s WHERE id = ? LIMIT 1", quoteIdent(tableName))
	var n int
	err := db.QueryRow(query, id).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("checking existence in %q: %w", tableName, err)
	}
	return true, nil
}

// scanRows converts sql.Rows into a slice of column maps.
func scanRows(rows *sql.Rows) ([]map[string]any, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("reading columns: %w", err)
	}

	var results []map[string]any
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, fmt.Errorf("scanning row: %w", err)
		}
		row := make(map[string]any, len(cols))
		for i, col := range cols {
			row[col] = vals[i]
		}
		results = append(results, row)
	}
	return results, rows.Err()
}
