package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/brendan-sadlier/gitvitals/internal/analyzer"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
)

// SchemaVersion is the JSON report schema version. Bump it on breaking changes.
const SchemaVersion = "1"

// jsonReport is the stable, versioned output shape. Field order here is the
// output order. Slices are never nil, so they always render as [] rather than null.
type jsonReport struct {
	SchemaVersion string             `json:"schema_version"`
	Repository    string             `json:"repository"`
	Branch        string             `json:"branch"`
	DurationMS    int64              `json:"duration_ms"`
	Summary       jsonSummary        `json:"summary"`
	Findings      []findings.Finding `json:"findings"`
	Errors        []jsonError        `json:"errors"`
}

// jsonSummary counts all findings, including any hidden by --severity.
type jsonSummary struct {
	Total    int `json:"total"`
	Shown    int `json:"shown"`
	Critical int `json:"critical"`
	High     int `json:"high"`
	Medium   int `json:"medium"`
	Low      int `json:"low"`
	Info     int `json:"info"`
}

type jsonError struct {
	Scanner string `json:"scanner"`
	Message string `json:"message"`
}

// JSON renders a machine-readable report.
type JSON struct{ opts Options }

// NewJSON returns a JSON renderer.
func NewJSON(opts Options) *JSON { return &JSON{opts: opts} }

// Render implements Renderer.
func (j *JSON) Render(w io.Writer, res *analyzer.AnalysisResult) error {
	shown := res.Findings.Filter(j.opts.MinSeverity).Sorted()
	s := res.Summary

	doc := jsonReport{
		SchemaVersion: SchemaVersion,
		Repository:    res.Repository,
		Branch:        res.Branch,
		DurationMS:    res.Duration.Milliseconds(),
		Summary: jsonSummary{
			Total:    s.Total,
			Shown:    len(shown),
			Critical: s.BySeverity[findings.SeverityCritical],
			High:     s.BySeverity[findings.SeverityHigh],
			Medium:   s.BySeverity[findings.SeverityMedium],
			Low:      s.BySeverity[findings.SeverityLow],
			Info:     s.BySeverity[findings.SeverityInfo],
		},
		Findings: append([]findings.Finding{}, shown...),
		Errors:   make([]jsonError, 0, len(res.ScannerErrors)),
	}
	for _, e := range res.ScannerErrors {
		msg, _, _ := strings.Cut(e.Message, "\n") // drop panic stack traces
		doc.Errors = append(doc.Errors, jsonError{Scanner: e.Scanner, Message: msg})
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false) // keep "<", ">" and "&" readable in paths and messages
	if err := enc.Encode(doc); err != nil {
		return fmt.Errorf("encode json report: %w", err)
	}
	return nil
}
