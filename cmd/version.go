package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is the build version, injected at build time via ldflags.
var Version = "dev"

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the graydex version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "graydex %s\n", Version)
		},
	}
}
