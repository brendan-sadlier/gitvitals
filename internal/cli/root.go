// Package cli contains the root command for the gitvitals CLI.
package cli

import (
	"fmt"
	"path/filepath"

	"github.com/brendan-sadlier/gitvitals/internal/config"

	"github.com/spf13/cobra"
)

// globalOptions holds the persistent flag values shared by every subcommand
type globalOptions struct {
	configPath string
	format     string
	severity   string
	noColour   bool
	ci         bool
	failOn     string
}

// NewRootCommand creates the root command for the gitvitals CLI.
func NewRootCommand() *cobra.Command {
	opts := &globalOptions{}
	cmd := &cobra.Command{
		Use:           "gitvitals",
		Short:         "Analyse the health of a Git repository",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	pf := cmd.PersistentFlags()
	pf.StringVar(&opts.configPath, "config", "", "path to config file (default: <repo root>/"+config.FileName+")")
	pf.StringVar(&opts.format, "format", config.FormatTerminal, "output format: terminal | json")
	pf.StringVar(&opts.severity, "severity", "info", "minimum severity to display: info | low | medium | high | critical")
	pf.BoolVar(&opts.noColour, "no-color", false, "disable coloured output (also respects NO_COLOR)")
	pf.BoolVar(&opts.noColour, "no-colour", false, "alias for --no-color")
	_ = pf.MarkHidden("no-colour")
	pf.BoolVar(&opts.ci, "ci", false, "exit with code 2 if any finding is at or above the CI threshold")
	pf.StringVar(&opts.failOn, "fail-on", "high", "CI threshold severity (implies --ci): info | low | medium | high | critical")

	cmd.AddCommand(
		newAnalyseCommand(opts),
		newHygieneCommand(opts),
		newInitCommand(),
		newConfigCommand(opts),
		newVersionCommand(),
	)
	return cmd
}

// overrides returns only the flags the user actually set, so file values
// survive when a flag is left at its default (flags > file > defaults).
func (o *globalOptions) overrides(cmd *cobra.Command) config.Overrides {
	var ov config.Overrides
	f := cmd.Flags()
	if f.Changed("format") {
		ov.Format = &o.format
	}
	if f.Changed("severity") {
		ov.MinSeverity = &o.severity
	}
	if f.Changed("no-color") || f.Changed("no-colour") {
		ov.NoColor = &o.noColour
	}
	if f.Changed("ci") {
		ov.CI = &o.ci
	}
	if f.Changed("fail-on") {
		ov.FailOn = &o.failOn
	}
	return ov
}

// loadConfig resolves the config file, applies flag overrides and validates.
// An explicit --config must exist the implicit repo-root file is optional.
func (o *globalOptions) loadConfig(cmd *cobra.Command, root string) (*config.Config, error) {
	var (
		cfg *config.Config
		err error
	)

	if o.configPath != "" {
		cfg, err = config.Load(o.configPath)
	} else {
		cfg, _, err = config.LoadOptional(filepath.Join(root, config.FileName))
	}

	if err != nil {
		return nil, err
	}

	cfg.Apply(o.overrides(cmd))
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid flags: %w", err)
	}
	return cfg, nil
}

func pathArgs(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return "."
}
