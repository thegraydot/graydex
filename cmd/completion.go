package cmd

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/thegraydot/graydex/internal/collection"
)

// completeCollection offers collection names for a command whose one argument
// is a collection.
func (a *App) completeCollection(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) != 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return a.collectionNames(toComplete)
}

// completeImport offers collection names for import's first argument, and
// leaves the second, the file to read, to the shell's file completion.
func (a *App) completeImport(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	switch len(args) {
	case 0:
		return a.collectionNames(toComplete)
	case 1:
		return nil, cobra.ShellCompDirectiveDefault
	default:
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
}

// completeCollectionList offers collection names for --collections. The flag
// takes a comma-separated list, so the names already typed before the last
// comma are kept in front of each candidate.
func (a *App) completeCollectionList(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	typed, partial := "", toComplete
	if i := strings.LastIndex(toComplete, ","); i >= 0 {
		typed, partial = toComplete[:i+1], toComplete[i+1:]
	}
	names, directive := a.collectionNames(partial)
	for i, n := range names {
		names[i] = typed + n
	}
	return names, directive
}

// collectionNames returns the collections whose names start with prefix.
func (a *App) collectionNames(prefix string) ([]string, cobra.ShellCompDirective) {
	names, err := collection.List(a.home)
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	var out []string
	for _, n := range names {
		if strings.HasPrefix(n, prefix) {
			out = append(out, n)
		}
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}
