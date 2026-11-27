package analyzer

import (
	"context"
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
	"github.com/brendan-sadlier/gitvitals/internal/git"
)

// ScannerError records a failure in a single scanner.
type ScannerError struct {
	Scanner string `json:"scanner"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e ScannerError) Error() string { return e.Scanner + ": " + e.Message }
func (e ScannerError) Unwrap() error { return e.Err }

// AnalysisResult is the outcome of a run.
type AnalysisResult struct {
	Repository    string              `json:"repository"`
	Branch        string              `json:"branch"`
	Findings      findings.Collection `json:"findings"`
	Summary       findings.Summary    `json:"summary"`
	Duration      time.Duration       `json:"duration"`
	ScannerErrors []ScannerError      `json:"errors"`
}

// Runner executes scanners concurrently with a bounded worker pool.
type Runner struct {
	registry *Registry
	now      func() time.Time
}

// NewRunner creates a runner for the given registry.
func NewRunner(reg *Registry) *Runner { return &Runner{registry: reg, now: time.Now} }

// Run executes all enabled scanners. A failing (or panicking) scanner is
// recorded in ScannerErrors and does not affect the others. The returned
// error is non-nil only for run-level failures such as cancellation.
func (r *Runner) Run(ctx context.Context, repo *git.Repository, cfg *config.Config) (*AnalysisResult, error) {
	if repo == nil {
		return nil, fmt.Errorf("repository is nil")
	}
	if cfg == nil {
		cfg = config.Default()
	}
	start := r.now()
	workers := max(1, cfg.Analysis.Workers)
	scanners := r.registry.Enabled()

	var (
		mu       sync.Mutex
		all      findings.Collection
		scanErrs []ScannerError
		wg       sync.WaitGroup
		sem      = make(chan struct{}, workers)
	)

loop:
	for _, s := range scanners {
		select {
		case <-ctx.Done():
			break loop
		case sem <- struct{}{}:
		}
		wg.Add(1)
		go func(s Scanner) {
			defer wg.Done()
			defer func() { <-sem }()
			got, err := runOne(ctx, s, repo, cfg)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				scanErrs = append(scanErrs, ScannerError{Scanner: s.Name(), Message: err.Error(), Err: err})
				return
			}
			for _, f := range got {
				all = append(all, f.WithID())
			}
		}(s)
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("analysis cancelled: %w", err)
	}

	slices.SortFunc(scanErrs, func(a, b ScannerError) int { return strings.Compare(a.Scanner, b.Scanner) })
	sorted := all.Sorted()
	return &AnalysisResult{
		Repository:    repo.Root(),
		Branch:        repo.Branch(),
		Findings:      sorted,
		Summary:       sorted.Summarise(),
		Duration:      r.now().Sub(start),
		ScannerErrors: scanErrs,
	}, nil
}

func runOne(ctx context.Context, s Scanner, repo *git.Repository, cfg *config.Config) (out []findings.Finding, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v\n%s", p, debug.Stack())
		}
	}()
	return s.Scan(ctx, repo, cfg)
}
