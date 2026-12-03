package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/brendan-sadlier/gitvitals/internal/config"

	"github.com/spf13/cobra"
)

const initHeader = `# GitVitals configuration.
# Docs: https://github.com/brendan-sadlier/gitvitals/blob/main/docs/configuration.md
`

// newInitCommand is the only command that writes to disk.
func newInitCommand() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "init [dir]",
		Short: "Write a default " + config.FileName,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := filepath.Join(pathArgs(args), config.FileName)

			body, err := config.Default().Marshal()
			if err != nil {
				return fmt.Errorf("render default config: %w", err)
			}

			flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL // atomic "refuse if exists"
			if force {
				flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
			}
			f, err := os.OpenFile(target, flags, 0o644) //nolint:gosec // config is meant to be committed and shared
			if errors.Is(err, fs.ErrExist) {
				return fmt.Errorf("%s already exists (use --force to overwrite)", target)
			}
			if err != nil {
				return fmt.Errorf("create %s: %w", target, err)
			}
			if _, err := f.Write(append([]byte(initHeader), body...)); err != nil {
				_ = f.Close()
				return fmt.Errorf("write %s: %w", target, err)
			}
			if err := f.Close(); err != nil {
				return fmt.Errorf("close %s: %w", target, err)
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Wrote %s\n", target)
			return err
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "overwrite an existing config file")
	return cmd
}
