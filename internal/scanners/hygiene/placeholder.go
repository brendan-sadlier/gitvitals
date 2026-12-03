// Package hygiene implements the repository hygiene rules (GV001–GV005).
package hygiene

import (
	"context"
	"fmt"

	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
	"github.com/brendan-sadlier/gitvitals/internal/git"
)

// PlaceholderRuleID marks the temporary end-to-end finding. Delete in Phase 4.
const PlaceholderRuleID = "GV000"

// Placeholder proves the CLI → analyzer → report pipeline works end to end.
type Placeholder struct{}

// NewPlaceholder returns the placeholder scanner.
func NewPlaceholder() *Placeholder { return &Placeholder{} }

// Name implements analyzer.Scanner.
func (*Placeholder) Name() string { return "hygiene/placeholder" }

// Category implements analyzer.Scanner.
func (*Placeholder) Category() findings.Category { return findings.CategoryHygiene }

// Scan reports how many tracked files are in scope after exclusions.
func (*Placeholder) Scan(ctx context.Context, repo *git.Repository, cfg *config.Config) ([]findings.Finding, error) {
	files, err := repo.TrackedFiles(ctx)
	if err != nil {
		return nil, err
	}
	m, err := config.NewMatcher(cfg.Exclusions.Paths)
	if err != nil {
		return nil, err
	}
	kept := m.Filter(files)

	return []findings.Finding{{
		RuleID:   PlaceholderRuleID,
		Title:    "Repository scanned",
		Severity: findings.SeverityInfo,
		Category: findings.CategoryHygiene,
		Description: fmt.Sprintf("%d tracked file(s) inspected, %d excluded by configuration.",
			len(kept), len(files)-len(kept)),
		Recommendation: "No action needed. This placeholder is replaced by real hygiene rules in Phase 4.",
	}}, nil
}
