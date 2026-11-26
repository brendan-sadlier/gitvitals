// Package cli contains the root command for the gitvitals CLI.
package cli

import "github.com/spf13/cobra"

// NewRootCommand creates the root command for the gitvitals CLI.
func NewRootCommand() *cobra.Command {
	return &cobra.Command{
		Use:           "gitvitals",
		Short:         "Analyse the health of a Git repository",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
}
