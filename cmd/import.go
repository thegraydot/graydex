package cmd

import (
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/thegraydot/graydex/internal/collection"
	"github.com/thegraydot/graydex/internal/db"
	"github.com/thegraydot/graydex/internal/importer"
	"github.com/thegraydot/graydex/internal/schema"
)

func (a *App) newImportCmd() *cobra.Command {
	var hasHeader bool
	var noHeader bool
	var idOverride string

	cmd := &cobra.Command{
		Use:   "import <collection> <file>",
		Short: "Import items from a CSV or JSON file",
		Long: `Import reads a CSV or JSON file and adds each row as an item in the collection.

The format is inferred from the file extension: .json is parsed as a JSON array
of objects, anything else is parsed as CSV.

For CSV, graydex auto-detects whether the first row is a header by matching
column names against the schema. Use --header or --no-header to override.

Import is all-or-nothing. Every row is validated first; if any row fails,
nothing is written and all errors are reported so the input can be fixed.
Unknown columns and keys are ignored. Any incoming id value is ignored.

If the collection schema declares id_fields, each row's id is derived
deterministically from those field values, so re-running the same import
skips rows that already exist instead of duplicating them. The --id flag
overrides the schema's id_fields for this run.`,
		Example: `  # Import a CSV, detecting whether its first row is a header
  graydex import records records.csv

  # Import a JSON array of objects
  graydex import records records.json

  # Import a CSV whose first row is data, mapping columns by position
  graydex import records records.csv --no-header

  # Make each item's id from its artist and title for this import
  graydex import records records.csv --id artist,title`,
		Args:              cobra.ExactArgs(2),
		ValidArgsFunction: a.completeImport,
		RunE: func(cmd *cobra.Command, args []string) error {
			if hasHeader && noHeader {
				return fmt.Errorf("--header and --no-header are mutually exclusive")
			}
			return a.runImport(cmd.ErrOrStderr(), args[0], args[1], hasHeader, noHeader, parseCommaList(idOverride))
		},
	}

	cmd.Flags().BoolVar(&hasHeader, "header", false, "treat the first CSV row as a header")
	cmd.Flags().BoolVar(&noHeader, "no-header", false, "treat the first CSV row as data, mapping columns by position")
	cmd.Flags().StringVar(&idOverride, "id", "", "comma-separated fields to make each id from, overriding the schema's id_fields")
	return cmd
}

func (a *App) runImport(status io.Writer, collectionName, filePath string, hasHeader, noHeader bool, idOverride []string) error {
	c, database, err := a.openCollection(collectionName)
	if err != nil {
		return err
	}
	defer database.Close()

	idFields := collection.ResolveIDFields(c, idOverride)
	if err := collection.ValidateIDFields(c, idFields); err != nil {
		return fmt.Errorf("id field configuration: %w", err)
	}

	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	format := importer.DetectFormat(filePath)
	a.logger.Debug("parsing file", slog.String("path", filePath), slog.String("format", string(format)))

	opts := importer.Options{Format: format}

	if format == importer.FormatCSV {
		opts.HasHeader, err = a.resolveHeaderMode(f, c, hasHeader, noHeader)
		if err != nil {
			return err
		}
	}

	result, err := importer.Parse(f, c, opts)
	if err != nil {
		return fmt.Errorf("parsing %q: %w", filePath, err)
	}

	if !result.Valid() {
		rows := make([]string, len(result.Errors))
		for i, e := range result.Errors {
			rows[i] = "  - " + e.Error()
		}
		return fmt.Errorf("import aborted: %d row(s) failed validation, nothing was written\n%s", len(result.Errors), strings.Join(rows, "\n"))
	}

	if len(idFields) > 0 {
		a.logger.Debug("deriving deterministic ids", slog.Any("fields", idFields))
	}

	toInsert, skipped, err := a.splitNewAndDuplicate(database, c, idFields, result.Rows)
	if err != nil {
		return err
	}

	if len(toInsert) > 0 {
		if err := db.InsertBatch(database, c.Name, toInsert); err != nil {
			return err
		}
	}

	fmt.Fprintf(status, "[+] Imported %d item(s) into %s", len(toInsert), c.DisplayName)
	if skipped > 0 {
		fmt.Fprintf(status, ", skipped %d duplicate(s)", skipped)
	}
	fmt.Fprintln(status)

	return nil
}

// splitNewAndDuplicate computes deterministic ids for each row when id_fields
// are configured, then partitions the rows into those to insert and those that
// already exist. Duplicates within the same file are also skipped so they do not
// cause a primary key violation that would roll back the whole import.
func (a *App) splitNewAndDuplicate(database *sql.DB, c *schema.Collection, idFields []string, rows []map[string]any) ([]map[string]any, int, error) {
	if len(idFields) == 0 {
		return rows, 0, nil
	}

	var toInsert []map[string]any
	skipped := 0
	seen := make(map[string]bool)

	for _, row := range rows {
		var id string
		if c.IDStrategy == schema.IDStrategyComposite {
			// Build the readable key (e.g. "AZEROTH_001_orig") and hash it.
			key := collection.CompositeID(idFields, row)
			id = db.DeterministicID(c.Name, []string{key})
		} else {
			parts := collection.IDKeyParts(c, idFields, row)
			id = db.DeterministicID(c.Name, parts)
		}

		if seen[id] {
			skipped++
			a.logger.Debug("skipped duplicate within file", slog.String("id", id), slog.String("fields", describeIDFields(idFields, row)))
			continue
		}

		exists, err := db.Exists(database, c.Name, id)
		if err != nil {
			return nil, 0, fmt.Errorf("checking row %q: %w", id, err)
		}
		if exists {
			skipped++
			a.logger.Debug("skipped duplicate already in database", slog.String("id", id), slog.String("fields", describeIDFields(idFields, row)))
			continue
		}

		seen[id] = true
		row["id"] = id
		toInsert = append(toInsert, row)
	}

	return toInsert, skipped, nil
}

// describeIDFields formats the id field values for debug output.
func describeIDFields(idFields []string, row map[string]any) string {
	pairs := make([]string, 0, len(idFields))
	for _, name := range idFields {
		pairs = append(pairs, fmt.Sprintf("%s=%v", name, row[name]))
	}
	return strings.Join(pairs, ", ")
}

// parseCommaList splits a comma-separated flag value into trimmed, non-empty parts.
func parseCommaList(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := parts[:0]
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// resolveHeaderMode determines whether a CSV has a header, honouring explicit
// flags and falling back to auto-detection.
func (a *App) resolveHeaderMode(f *os.File, c *schema.Collection, hasHeader, noHeader bool) (importer.HasHeader, error) {
	switch {
	case hasHeader:
		return importer.WithHeader, nil
	case noHeader:
		return importer.WithoutHeader, nil
	default:
		detected, err := importer.DetectHeader(f, c)
		if err != nil {
			return importer.WithoutHeader, fmt.Errorf("detecting header: %w", err)
		}
		if detected == importer.WithHeader {
			a.logger.Debug("detected a header row", slog.String("override", "--no-header"))
		} else {
			a.logger.Debug("detected no header row", slog.String("override", "--header"))
		}
		return detected, nil
	}
}
