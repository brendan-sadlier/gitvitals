package cli

import (
	"slices"

	"github.com/brendan-sadlier/gitvitals/internal/analyzer"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
	"github.com/brendan-sadlier/gitvitals/internal/scanners/hygiene"
)

// allScanners lists every built-in scanner.
func allScanners() []analyzer.Scanner {
	return hygiene.Scanners()
}

// newRegistry registers all scanners, disabling any outside categories
// (when categories is non-empty).
func newRegistry(categories ...findings.Category) (*analyzer.Registry, error) {
	reg := analyzer.NewRegistry()
	for _, s := range allScanners() {
		if err := reg.Register(s); err != nil {
			return nil, err
		}
		if len(categories) > 0 && !slices.Contains(categories, s.Category()) {
			if err := reg.Disable(s.Name()); err != nil {
				return nil, err
			}
		}
	}
	return reg, nil
}
