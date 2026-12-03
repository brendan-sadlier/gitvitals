package report

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/brendan-sadlier/gitvitals/internal/analyzer"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
)

const (
	ansiReset  = "\x1b[0m"
	ansiBold   = "\x1b[1m"
	ansiDim    = "\x1b[2m"
	ansiRed    = "\x1b[31m"
	ansiYellow = "\x1b[33m"
	ansiCyan   = "\x1b[36m"
	ansiBlue   = "\x1b[34m"
)

// Terminal renders a human-readable report.
type Terminal struct{ opts Options }

// NewTerminal returns a terminal renderer.
func NewTerminal(opts Options) *Terminal { return &Terminal{opts: opts} }

// Render implements Renderer.
func (t *Terminal) Render(w io.Writer, res *analyzer.AnalysisResult) error {
	p := &printer{w: w, color: t.opts.Color}
	shown := res.Findings.Filter(t.opts.MinSeverity)

	// Header
	p.linef("%s", p.style(ansiBold, "GitVitals report"))
	p.linef("%s", strings.Repeat("=", 40))
	p.linef("Repository: %s", res.Repository)
	p.linef("Branch:     %s", res.Branch)
	p.linef("Duration:   %s", res.Duration.Round(time.Millisecond))
	p.linef("")

	// Summary
	s := res.Summary
	p.linef("Findings: %d total (%d critical, %d high, %d medium, %d low, %d info)",
		s.Total,
		s.BySeverity[findings.SeverityCritical],
		s.BySeverity[findings.SeverityHigh],
		s.BySeverity[findings.SeverityMedium],
		s.BySeverity[findings.SeverityLow],
		s.BySeverity[findings.SeverityInfo],
	)
	if hidden := len(res.Findings) - len(shown); hidden > 0 {
		p.linef("%s", p.style(ansiDim, fmt.Sprintf("%d finding(s) below %s hidden", hidden, t.opts.MinSeverity)))
	}

	// Findings
	if len(shown) == 0 {
		p.linef("")
		p.linef("No findings at or above %s.", t.opts.MinSeverity)
	}
	for i, f := range shown {
		p.linef("")
		p.linef("%d. %s %s  %s", i+1, p.severity(f.Severity), p.style(ansiBold, f.RuleID), f.Title)
		p.linef("   Where: %s", location(f))
		if f.Description != "" {
			p.linef("   Why:   %s", f.Description)
		}
		if f.Recommendation != "" {
			p.linef("   Fix:   %s", f.Recommendation)
		}
		if f.DocsURL != "" {
			p.linef("   Docs:  %s", f.DocsURL)
		}
	}

	// Scanner errors
	if len(res.ScannerErrors) > 0 {
		p.linef("")
		p.linef("%s", p.style(ansiRed, "Scanner errors:"))
		for _, e := range res.ScannerErrors {
			msg, _, _ := strings.Cut(e.Message, "\n") // drop panic stack traces
			p.linef("  - %s: %s", e.Scanner, msg)
		}
	}
	return p.err
}

func location(f findings.Finding) string {
	switch {
	case f.File == "":
		return "repository"
	case f.Line > 0:
		return fmt.Sprintf("%s:%d", f.File, f.Line)
	default:
		return f.File
	}
}

// printer writes lines and remembers the first write error.
type printer struct {
	w     io.Writer
	color bool
	err   error
}

func (p *printer) linef(format string, args ...any) {
	if p.err != nil {
		return
	}
	_, p.err = fmt.Fprintf(p.w, format+"\n", args...)
}

func (p *printer) style(code, s string) string {
	if !p.color {
		return s
	}
	return code + s + ansiReset
}

func (p *printer) severity(s findings.Severity) string {
	label := fmt.Sprintf("[%s]", strings.ToUpper(s.String()))
	switch s {
	case findings.SeverityCritical, findings.SeverityHigh:
		return p.style(ansiRed, label)
	case findings.SeverityMedium:
		return p.style(ansiYellow, label)
	case findings.SeverityLow:
		return p.style(ansiCyan, label)
	default:
		return p.style(ansiBlue, label)
	}
}
