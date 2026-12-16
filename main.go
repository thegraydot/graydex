// Command graydex tracks personal collections defined by a TOML schema.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/thegraydot/graydex/cmd"
)

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[!] %v\n", err)
		os.Exit(1)
	}

	root := cmd.NewRootCmd(home, os.Stdout, os.Stderr)
	if err := root.Execute(); err != nil {
		var ec *cmd.ExitCodeError
		if errors.As(err, &ec) {
			os.Exit(ec.Code)
		}
		fmt.Fprintf(os.Stderr, "[!] %v\n", err)
		os.Exit(1)
	}
}
