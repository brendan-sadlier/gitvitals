// Package analyzer defines the Scanner interface, the registry and the concurrent runner.
package analyzer

import (
	"context"

	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
	"github.com/brendan-sadlier/gitvitals/internal/git"
)

// Scanner inspects a repository and reports findings. Scanners must be
// read-only and safe for concurrent use with other scanners.
type Scanner interface {
	Name() string
	Category() findings.Category
	Scan(ctx context.Context, repo *git.Repository, cfg *config.Config) ([]findings.Finding, error)
}
