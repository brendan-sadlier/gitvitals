// Package hygiene implements the repository hygiene rules (GV001–GV005).
package hygiene

import (
	"context"
	"fmt"
	"strings"

	"github.com/brendan-sadlier/gitvitals/internal/analyzer"
	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
	"github.com/brendan-sadlier/gitvitals/internal/git"
)

const docsBaseURL = "https://github.com/brendan-sadlier/gitvitals/blob/main/docs/rules.md#"

// Scanners returns every hygiene rule, one scanner per rule.
func Scanners() []analyzer.Scanner {
	return []analyzer.Scanner{
		NewLargeFiles(),
		NewEnvFiles(),
		NewMissingReadme(),
		NewMissingLicense(),
		NewMissingGitignore(),
	}
}

// base supplies Name and Category for a rule.
type base struct{ id string }

func (b base) Name() string                    { return "hygiene/" + b.id }
func (base) Category() findings.Category       { return findings.CategoryHygiene }
func (b base) enabled(cfg *config.Config) bool { return cfg.RuleEnabled(b.id) }

// newFinding builds a finding with the configured severity and a stable ID.
func (b base) newFinding(cfg *config.Config, file, title, description, recommendation string) findings.Finding {
	return findings.Finding{
		ID:             findings.NewID(b.id, file, 0),
		RuleID:         b.id,
		Title:          title,
		Description:    description,
		Severity:       cfg.RuleSeverity(b.id),
		Category:       findings.CategoryHygiene,
		File:           file,
		Recommendation: recommendation,
		DocsURL:        docsBaseURL + strings.ToLower(b.id),
	}
}

// scopedFiles returns tracked files with configured exclusions removed.
func scopedFiles(ctx context.Context, repo *git.Repository, cfg *config.Config) ([]string, error) {
	files, err := repo.TrackedFiles(ctx)
	if err != nil {
		return nil, err
	}
	m, err := config.NewMatcher(cfg.Exclusions.Paths)
	if err != nil {
		return nil, err
	}
	return m.Filter(files), nil
}

// hasRootFile reports whether any tracked file at the repo root matches.
// match receives the lower-cased file name. Exclusions are deliberately not
// applied: excluding README.md from scanning doesn't make it missing.
func hasRootFile(ctx context.Context, repo *git.Repository, match func(lowerName string) bool) (bool, error) {
	files, err := repo.TrackedFiles(ctx)
	if err != nil {
		return false, err
	}
	for _, f := range files {
		if !strings.Contains(f, "/") && match(strings.ToLower(f)) {
			return true, nil
		}
	}
	return false, nil
}

// humanBytes formats n using binary units (KiB, MiB, ...).
func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
