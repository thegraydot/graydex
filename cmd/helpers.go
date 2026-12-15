package cmd

import (
	"database/sql"
	"fmt"

	"github.com/thegraydot/graydex/internal/collection"
	"github.com/thegraydot/graydex/internal/db"
	"github.com/thegraydot/graydex/internal/schema"
)

// openCollection loads a collection schema and opens its database, running any pending migrations.
func (a *App) openCollection(name string) (*schema.Collection, *sql.DB, error) {
	schemaPath, err := collection.SchemaPath(name)
	if err != nil {
		return nil, nil, err
	}

	a.verbosef("loading schema from %s", schemaPath)

	c, err := schema.Load(schemaPath)
	if err != nil {
		return nil, nil, fmt.Errorf("loading schema for %q: %w", name, err)
	}

	dbPath, err := collection.DBPath(name)
	if err != nil {
		return nil, nil, err
	}

	a.verbosef("opening database at %s", dbPath)

	database, err := db.Open(dbPath)
	if err != nil {
		return nil, nil, fmt.Errorf("opening database for %q: %w", name, err)
	}

	if err := db.Initialise(database, c); err != nil {
		database.Close()
		return nil, nil, fmt.Errorf("initialising database for %q: %w", name, err)
	}

	return c, database, nil
}
