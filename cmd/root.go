// Package cmd defines the graydex CLI commands.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// verbose holds the global --verbose flag state, set by the persistent flag on
// the root command and read by individual subcommands via Verbose and Verbosef.
var verbose bool

var rootCmd = &cobra.Command{
	Use:   "graydex",
	Short: "A CLI tool for tracking personal collections",
	Long: `graydex tracks any collection you define.
Collections are configured with a TOML schema in ~/.graydex/<name>/schema.toml.`,
	SilenceErrors: true,
	SilenceUsage:  true,
	Version:       Version,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Verbose reports whether the global --verbose flag was set.
func Verbose() bool { return verbose }

// Verbosef writes a formatted message to stderr only when --verbose is set.
func Verbosef(format string, args ...any) {
	if !verbose {
		return
	}
	if len(format) == 0 || format[len(format)-1] != '\n' {
		format += "\n"
	}
	fmt.Fprintf(os.Stderr, format, args...)
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")

	rootCmd.AddCommand(
		newVersionCmd(),
		newSchemaCmd(),
		newImportCmd(),
		newExportCmd(),
	)
}
