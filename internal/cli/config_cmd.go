package cli

import (
	"github.com/brendan-sadlier/gitvitals/internal/git"

	"github.com/spf13/cobra"
)

func newConfigCommand(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect configuration",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "show [path]",
		Short: "Print the effective configuration (defaults + file + flags)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := pathArgs(args)
			// Prefer the repo root so the same file as `analyse` is used;
			// fall back to the given directory outside a repo.
			if repo, err := git.Discover(cmd.Context(), root); err == nil {
				root = repo.Root()
			}
			cfg, err := opts.loadConfig(cmd, root)
			if err != nil {
				return err
			}
			b, err := cfg.Marshal()
			if err != nil {
				return err
			}
			_, err = cmd.OutOrStdout().Write(b)
			return err
		},
	})
	return cmd
}
