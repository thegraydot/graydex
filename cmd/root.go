// Package cmd defines the graydex CLI commands.
package cmd

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// ExitCodeError is returned by a command that has already produced its output
// and needs to set the process exit code itself.
type ExitCodeError struct{ Code int }

func (e *ExitCodeError) Error() string { return "" }

// App holds the dependencies shared by every subcommand.
type App struct {
	home    string
	errw    io.Writer
	verbose bool
}

// NewRootCmd builds graydex's command tree, keeping collections under home and
// writing output to out and errw.
func NewRootCmd(home string, out, errw io.Writer) *cobra.Command {
	a := &App{home: home, errw: errw}

	root := &cobra.Command{
		Use:   "graydex",
		Short: "A CLI tool for tracking personal collections",
		Long: `graydex tracks any collection you define.
Collections are configured with a TOML schema in ~/.graydex/<name>/schema.toml.`,
		SilenceErrors: true,
		SilenceUsage:  true,
		Version:       Version,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fmt.Fprint(cmd.ErrOrStderr(), cmd.UsageString())
			return &ExitCodeError{Code: 1}
		},
	}
	root.SetOut(out)
	root.SetErr(errw)

	root.PersistentFlags().BoolVarP(&a.verbose, "verbose", "v", false, "Enable verbose output")
	root.AddCommand(
		newVersionCmd(),
		a.newSchemaCmd(),
		a.newImportCmd(),
		a.newExportCmd(),
	)
	return root
}

// verbosef writes a formatted message to the error writer only when --verbose
// is set.
func (a *App) verbosef(format string, args ...any) {
	if !a.verbose {
		return
	}
	if len(format) == 0 || format[len(format)-1] != '\n' {
		format += "\n"
	}
	fmt.Fprintf(a.errw, format, args...)
}
