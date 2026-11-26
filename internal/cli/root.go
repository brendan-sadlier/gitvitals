package cli

import "github.com/spf13/cobra"

func NewRootCommand() *cobra.Command {
	return &cobra.Command{
		Use:           "gitvitals",
		Short:         "Analyse the health of a Git repository",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
}
