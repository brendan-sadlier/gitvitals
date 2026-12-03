package report

import (
	"bytes"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/brendan-sadlier/gitvitals/internal/analyzer"
	"github.com/brendan-sadlier/gitvitals/internal/findings"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleResult() *analyzer.AnalysisResult {
	fs := findings.Collection{
		{RuleID: "GV002", Title: "Committed .env file", File: ".env", Severity: findings.SeverityHigh,
			Description: "May contain secrets.", Recommendation: "Remove it and rotate secrets.",
			DocsURL: "https://example.com/GV002"},
		{RuleID: "GV003", Title: "Missing README", Severity: findings.SeverityLow,
			Description: "No README at root.", Recommendation: "Add a README.md."},
		{RuleID: "GV001", Title: "Large file", File: "big.bin", Line: 3, Severity: findings.SeverityMedium},
	}.Sorted()
	return &analyzer.AnalysisResult{
		Repository: "/tmp/repo",
		Branch:     "main",
		Findings:   fs,
		Summary:    fs.Summarise(),
		Duration:   1234567 * time.Microsecond,
		ScannerErrors: []analyzer.ScannerError{
			{Scanner: "broken", Message: "panic: boom\ngoroutine 1 [running]:"},
		},
	}
}

func render(t *testing.T, opts Options) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, NewTerminal(opts).Render(&buf, sampleResult()))
	return buf.String()
}

func TestTerminalRendersEverything(t *testing.T) {
	out := render(t, Options{MinSeverity: findings.SeverityInfo})

	for _, want := range []string{
		"GitVitals report",
		"Repository: /tmp/repo",
		"Branch:     main",
		"Duration:   1.235s",
		"Findings: 3 total (0 critical, 1 high, 1 medium, 1 low, 0 info)",
		"1. [HIGH] GV002  Committed .env file",
		"Where: .env",
		"Why:   May contain secrets.",
		"Fix:   Remove it and rotate secrets.",
		"Docs:  https://example.com/GV002",
		"Where: big.bin:3",
		"Where: repository",
		"Scanner errors:",
		"  - broken: panic: boom",
	} {
		assert.Contains(t, out, want)
	}
	assert.NotContains(t, out, "goroutine", "stack traces are trimmed")
	assert.NotContains(t, out, "\x1b[", "no ANSI codes without colour")
}

func TestTerminalFiltersBySeverity(t *testing.T) {
	out := render(t, Options{MinSeverity: findings.SeverityHigh})
	assert.Contains(t, out, "GV002")
	assert.NotContains(t, out, "GV001")
	assert.NotContains(t, out, "GV003")
	assert.Contains(t, out, "2 finding(s) below high hidden")
	assert.Contains(t, out, "Findings: 3 total", "summary counts everything")
}

func TestTerminalNoFindings(t *testing.T) {
	var buf bytes.Buffer
	res := &analyzer.AnalysisResult{Repository: "/r", Branch: "main", Summary: findings.Collection{}.Summarise()}
	require.NoError(t, NewTerminal(Options{}).Render(&buf, res))
	assert.Contains(t, buf.String(), "No findings at or above info.")
}

func TestTerminalColour(t *testing.T) {
	out := render(t, Options{Color: true})
	assert.Contains(t, out, ansiRed+"[HIGH]"+ansiReset)
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestTerminalReturnsWriteError(t *testing.T) {
	err := NewTerminal(Options{}).Render(failingWriter{}, sampleResult())
	require.ErrorContains(t, err, "disk full")
}

func TestColorEnabled(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	assert.False(t, ColorEnabled(&bytes.Buffer{}, false), "non-file writer")
	assert.False(t, ColorEnabled(os.Stdout, true), "explicitly disabled")
	t.Setenv("NO_COLOR", "1")
	assert.False(t, ColorEnabled(os.Stdout, false), "NO_COLOR")
}

func TestNewRenderer(t *testing.T) {
	r, err := New("terminal", Options{})
	require.NoError(t, err)
	assert.IsType(t, &Terminal{}, r)

	_, err = New("json", Options{})
	require.ErrorIs(t, err, ErrNotImplemented)

	_, err = New("xml", Options{})
	require.Error(t, err)
}
