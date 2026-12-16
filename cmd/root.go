// Package cmd defines the graydex CLI commands.
package cmd

import (
	"fmt"
	"io"
	"log/slog"

	"github.com/spf13/cobra"
)

// ExitCodeError is returned by a command that has already produced its output
// and needs to set the process exit code itself.
type ExitCodeError struct{ Code int }

func (e *ExitCodeError) Error() string { return "" }

// App holds the dependencies shared by every subcommand.
type App struct {
	home   string
	debug  bool
	logger *slog.Logger
}

// NewRootCmd builds graydex's command tree, keeping collections under home and
// writing output to out and errw.
func NewRootCmd(home string, out, errw io.Writer) *cobra.Command {
	a := &App{home: home}

	root := &cobra.Command{
		Use:   "graydex",
		Short: "A CLI tool for tracking personal collections",
		Long: `graydex tracks any collection you define.
Collections are configured with a TOML schema in ~/.graydex/<name>/schema.toml.`,
		SilenceErrors: true,
		SilenceUsage:  true,
		Version:       Version,
		PersistentPreRun: func(cmd *cobra.Command, _ []string) {
			a.logger = newLogger(cmd.ErrOrStderr(), a.debug)
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			fmt.Fprint(cmd.ErrOrStderr(), cmd.UsageString())
			return &ExitCodeError{Code: 1}
		},
	}
	root.SetOut(out)
	root.SetErr(errw)

	root.PersistentFlags().BoolVar(&a.debug, "debug", false, "write diagnostics to stderr")
	root.AddCommand(
		newVersionCmd(),
		a.newSchemaCmd(),
		a.newImportCmd(),
		a.newExportCmd(),
	)
	return root
}

// newLogger builds the diagnostics logger, at Warn unless --debug asked for
// Debug.
func newLogger(w io.Writer, debug bool) *slog.Logger {
	level := slog.LevelWarn
	if debug {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level}))
}
