package cmd

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/thegraydot/graydex/internal/collection"
	"github.com/thegraydot/graydex/internal/db"
	"github.com/thegraydot/graydex/internal/exporter"
	"github.com/thegraydot/graydex/internal/schema"
	"github.com/thegraydot/graydex/internal/web"
)

func (a *App) newExportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export collection data",
	}
	cmd.AddCommand(a.newExportCSVCmd(), a.newExportJSONCmd(), a.newExportWebCmd())
	return cmd
}

func (a *App) newExportCSVCmd() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:               "csv <collection>",
		Short:             "Export a collection to CSV",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: a.completeCollection,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runExportCSV(cmd.ErrOrStderr(), args[0], output)
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "", "output file, defaulting to <collection>.csv")
	return cmd
}

func (a *App) newExportJSONCmd() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:               "json <collection>",
		Short:             "Export a collection to JSON",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: a.completeCollection,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runExportJSON(cmd.ErrOrStderr(), args[0], output)
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "", "output file, defaulting to <collection>.json")
	return cmd
}

func (a *App) newExportWebCmd() *cobra.Command {
	var output string
	var names []string
	var summarise bool

	cmd := &cobra.Command{
		Use:   "web",
		Short: "Export collections as a self-contained static web site",
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runExportWeb(cmd.ErrOrStderr(), names, output, summarise)
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "graydex-export", "output directory")
	cmd.Flags().StringSliceVarP(&names, "collections", "c", nil, "collections to include, defaulting to all of them")
	cmd.Flags().BoolVar(&summarise, "summarise", false, "count identical items together: drop the id column, group matching rows and sum quantity")
	_ = cmd.RegisterFlagCompletionFunc("collections", a.completeCollectionList)
	return cmd
}

func (a *App) runExportCSV(status io.Writer, name, output string) error {
	c, database, err := a.openCollection(name)
	if err != nil {
		return err
	}
	defer database.Close()

	rows, err := db.QueryAll(database, c.Name)
	if err != nil {
		return fmt.Errorf("querying collection: %w", err)
	}

	if output == "" {
		output = name + ".csv"
	}

	a.logger.Debug("writing rows", slog.Int("rows", len(rows)), slog.String("path", output))

	if err := writeFile(output, func(w io.Writer) error { return exporter.WriteCSV(w, rows) }); err != nil {
		return fmt.Errorf("writing CSV: %w", err)
	}

	fmt.Fprintf(status, "[+] Exported %d item(s) to %s\n", len(rows), output)
	return nil
}

func (a *App) runExportJSON(status io.Writer, name, output string) error {
	c, database, err := a.openCollection(name)
	if err != nil {
		return err
	}
	defer database.Close()

	rows, err := db.QueryAll(database, c.Name)
	if err != nil {
		return fmt.Errorf("querying collection: %w", err)
	}

	if output == "" {
		output = name + ".json"
	}

	a.logger.Debug("writing rows", slog.Int("rows", len(rows)), slog.String("path", output))

	if err := writeFile(output, func(w io.Writer) error { return exporter.WriteJSON(w, rows) }); err != nil {
		return fmt.Errorf("writing JSON: %w", err)
	}

	fmt.Fprintf(status, "[+] Exported %d item(s) to %s\n", len(rows), output)
	return nil
}

func (a *App) runExportWeb(status io.Writer, names []string, outputDir string, summarise bool) error {
	var err error
	if len(names) == 0 {
		names, err = collection.List(a.home)
		if err != nil {
			return fmt.Errorf("listing collections: %w", err)
		}
		a.logger.Debug("discovered collections", slog.Any("names", names))
	}

	if len(names) == 0 {
		return fmt.Errorf("no collections found")
	}

	var collectionData []web.CollectionData

	for _, name := range names {
		c, database, err := a.openCollection(name)
		if err != nil {
			return err
		}

		rows, err := db.QueryAll(database, c.Name)
		database.Close()
		if err != nil {
			return fmt.Errorf("querying %q: %w", name, err)
		}

		a.logger.Debug("loaded rows", slog.String("collection", name), slog.Int("rows", len(rows)))

		data := buildWebData(c, rows)
		if summarise {
			data = web.Summarise(data)
			a.logger.Debug("summarised rows", slog.String("collection", name), slog.Int("rows", len(data.Rows)))
		}
		collectionData = append(collectionData, data)
	}

	if err := web.Generate(outputDir, collectionData); err != nil {
		return fmt.Errorf("generating web export: %w", err)
	}

	fmt.Fprintf(status, "[+] Exported %d collection(s) to %s\n", len(names), filepath.Join(outputDir, "index.html"))
	return nil
}

// writeFile creates path and fills it with write. The close error is kept
// because closing is where a failed write to a file can still surface, and
// dropping it would report a cut-short file as exported.
func writeFile(path string, write func(io.Writer) error) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	return write(f)
}

// buildWebData builds the web export payload from a collection's schema and rows.
// Only fields marked web = true in the schema are included, and rows are projected
// down to those fields so excluded data is never embedded in the generated HTML.
func buildWebData(c *schema.Collection, rows []map[string]any) web.CollectionData {
	webFields := schema.WebFields(c)

	cols := []web.Column{{Key: "id", Label: "ID", Type: "string"}}
	keep := map[string]bool{"id": true}

	for _, f := range webFields {
		col := web.Column{
			Key:   f.Name,
			Label: web.LabelFromName(f.Name),
			Type:  string(f.Type),
		}
		if f.Type == schema.FieldTypeEnum {
			col.Values = f.Values
		}
		cols = append(cols, col)
		keep[f.Name] = true
	}

	projected := make([]map[string]any, len(rows))
	for i, row := range rows {
		p := make(map[string]any, len(keep))
		for k, v := range row {
			if keep[k] {
				p[k] = v
			}
		}
		projected[i] = p
	}

	return web.CollectionData{
		Name:        c.Name,
		DisplayName: c.DisplayName,
		Columns:     cols,
		Rows:        projected,
	}
}
