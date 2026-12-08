package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/brendan-sadlier/gitvitals/internal/cli"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
)

func TestExitCode(t *testing.T) {
	threshold := &cli.ThresholdError{FailOn: findings.SeverityHigh, Count: 1}
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"success", nil, exitOK},
		{"threshold", threshold, exitThreshold},
		{"wrapped threshold", fmt.Errorf("x: %w", threshold), exitThreshold},
		{"scanner failure", &cli.ScannerFailureError{Count: 1}, exitFailure},
		{"generic", errors.New("boom"), exitFailure},
		{"cancelled", context.Canceled, exitFailure},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, exitCode(tt.err))
		})
	}
}

func TestReportPrintsOnlyOnError(t *testing.T) {
	var buf bytes.Buffer
	assert.Equal(t, exitOK, report(&buf, nil))
	assert.Empty(t, buf.String())

	assert.Equal(t, exitFailure, report(&buf, errors.New("boom")))
	assert.Equal(t, "error: boom\n", buf.String())
}
