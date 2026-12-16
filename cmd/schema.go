package cmd

import (
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"github.com/thegraydot/graydex/internal/collection"
	"github.com/thegraydot/graydex/internal/schema"
)

func (a *App) newSchemaCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "schema",
		Short: "Manage collection schemas",
	}
	cmd.AddCommand(a.newSchemaInitCmd(), a.newSchemaListCmd(), a.newSchemaValidateCmd())
	return cmd
}

func (a *App) newSchemaInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init <name>",
		Short: "Initialise a new collection schema",
		Long:  `Creates ~/.graydex/<name>/schema.toml with a commented skeleton to fill in.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runSchemaInit(cmd.ErrOrStderr(), args[0])
		},
	}
}

func (a *App) newSchemaListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all configured collections",
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			names, err := collection.List(a.home)
			if err != nil {
				return err
			}
			if len(names) == 0 {
				fmt.Fprintln(cmd.ErrOrStderr(), "[*] No collections found. Run: graydex schema init <name>")
				return nil
			}
			for _, n := range names {
				c, err := schema.Load(collection.SchemaPath(a.home, n))
				if err != nil {
					fmt.Fprintf(out, "  %s (schema error: %v)\n", n, err)
					continue
				}
				fmt.Fprintf(out, "  %-20s %s  (%d fields)\n", n, c.DisplayName, len(c.Fields))
			}
			return nil
		},
	}
}

func (a *App) newSchemaValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "validate <name>",
		Short:             "Validate a collection schema",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: a.completeCollection,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			schemaPath := collection.SchemaPath(a.home, name)
			a.logger.Debug("loading schema", slog.String("path", schemaPath))
			c, err := schema.Load(schemaPath)
			if err != nil {
				return err
			}
			a.logger.Debug("parsed schema", slog.Int("fields", len(c.Fields)), slog.Any("id_fields", c.IDFields))
			fmt.Fprintf(cmd.ErrOrStderr(), "[*] Schema %q is valid (%d fields defined)\n", c.DisplayName, len(c.Fields))
			return nil
		},
	}
}

func (a *App) runSchemaInit(status io.Writer, name string) error {
	if err := collection.EnsureDir(a.home, name); err != nil {
		return fmt.Errorf("creating collection directory: %w", err)
	}

	a.logger.Debug("collection directory", slog.String("path", collection.Dir(a.home, name)))

	schemaPath := collection.SchemaPath(a.home, name)

	if _, err := os.Stat(schemaPath); err == nil {
		return fmt.Errorf("schema already exists at %q", schemaPath)
	}

	if err := os.WriteFile(schemaPath, skeletonSchema(name), 0600); err != nil {
		return fmt.Errorf("writing schema: %w", err)
	}

	fmt.Fprintf(status, "[+] Created schema at %s\n", schemaPath)
	fmt.Fprintf(status, "[*] Edit the schema, then run: graydex import %s <file>\n", name)
	return nil
}

func skeletonSchema(name string) []byte {
	return []byte(fmt.Sprintf(`[collection]
name = %q
display_name = %q

# Optional: derive deterministic UUIDs from these field values.
# Re-running an import then skips rows whose id already exists.
# id_fields = ["field_a", "field_b"]

# Define your fields below.
# Supported types: string, int, float, bool, enum, date, url
#
# required = true   reject the row on import if this field is blank
# web      = true   include this field in the web export
# default  = <val>  value used when the field is blank
#
# [[fields]]
# name     = "title"
# type     = "string"
# required = true
# web      = true
#
# [[fields]]
# name   = "condition"
# type   = "enum"
# values = ["Mint", "Near Mint", "Good", "Poor"]
# web    = true
#
# [[fields]]
# name = "notes"
# type = "string"
# web  = false
`, name, name))
}
