package cli

import (
	"fmt"

	"github.com/brendan-sadlier/gitvitals/internal/analyzer"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
	"github.com/brendan-sadlier/gitvitals/internal/git"
	"github.com/brendan-sadlier/gitvitals/internal/report"

	"github.com/spf13/cobra"
)

func newAnalyseCommand(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:     "analyse [path]",
		Aliases: []string{"analyze"},
		Short:   "Run every enabled scanner against a repository",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAnalysis(cmd, opts, pathArgs(args))
		},
	}
}

func newHygieneCommand(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "hygiene [path]",
		Short: "Run only the repository hygiene scanners",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAnalysis(cmd, opts, pathArgs(args), findings.CategoryHygiene)
		},
	}
}

// runAnalysis discovers the repo, loads config, runs scanners and renders.
// If categories is non-empty, only scanners in those categories run.
//
// The report is always written first. After that:
//   - scanner failures return *ScannerFailureError (exit 1)
//   - in CI mode, findings at or above ci.fail_on return *ThresholdError (exit 2)
//
// --severity only affects what is displayed. The CI threshold checks every finding.
func runAnalysis(cmd *cobra.Command, opts *globalOptions, path string, categories ...findings.Category) error {
	ctx := cmd.Context()

	repo, err := git.Discover(ctx, path)
	if err != nil {
		return err
	}
	cfg, err := opts.loadConfig(cmd, repo.Root())
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	// Build the renderer before scanning so a bad format fails fast.
	renderer, err := report.New(cfg.Reporting.Format, report.Options{
		MinSeverity: cfg.MinSeverity(),
		Color:       report.ColorEnabled(out, cfg.Reporting.NoColor),
	})
	if err != nil {
		return err
	}
	reg, err := newRegistry(categories...)
	if err != nil {
		return err
	}
	res, err := analyzer.NewRunner(reg).Run(ctx, repo, cfg)
	if err != nil {
		return err
	}
	if err := renderer.Render(out, res); err != nil {
		return fmt.Errorf("render report: %w", err)
	}

	if n := len(res.ScannerErrors); n > 0 {
		return &ScannerFailureError{Count: n}
	}
	if cfg.CI.Enabled {
		if n := len(res.Findings.Filter(cfg.FailOn())); n > 0 {
			return &ThresholdError{FailOn: cfg.FailOn(), Count: n}
		}
	}
	return nil
}
