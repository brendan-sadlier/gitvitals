package cli

import (
	"fmt"

	"github.com/brendan-sadlier/gitvitals/internal/findings"
)

// ThresholdError means the analysis succeeded but at least one finding is at or above
// the CI threshold
type ThresholdError struct {
	FailOn findings.Severity
	Count  int
}

func (e *ThresholdError) Error() string {
	return fmt.Sprintf("%d finding(s) at or above %s (CI threshold)", e.Count, e.FailOn)
}

// ScannerFailureError means one or more scanners failed to run, so the analysis is incomplete.
type ScannerFailureError struct {
	Count int
}

func (e *ScannerFailureError) Error() string {
	return fmt.Sprintf("%d scanner(s) failed; results are incomplete", e.Count)
}
