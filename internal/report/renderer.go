// Package report provides a Renderer interface and implementations for different output formats.
package report

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/brendan-sadlier/gitvitals/internal/analyzer"
	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
)

// Renderer writes an analysis result in a specific format.
type Renderer interface {
	Render(w io.Writer, res *analyzer.AnalysisResult) error
}

// Options are shared by all renderers.
type Options struct {
	MinSeverity findings.Severity // findings below this are hidden (display only)
	Color       bool
}

// ErrNotImplemented is returned for formats planned in later phases.
var ErrNotImplemented = errors.New("not implemented yet")

// New returns the renderer for format.
func New(format string, opts Options) (Renderer, error) {
	switch format {
	case config.FormatTerminal:
		return NewTerminal(opts), nil
	case config.FormatJSON:
		return nil, fmt.Errorf("json output: %w (planned for Phase 5)", ErrNotImplemented)
	default:
		return nil, fmt.Errorf("unknown format %q", format)
	}
}

// ColorEnabled decides whether to emit ANSI colour. Colour is off when
// disabled is true, NO_COLOR is set (https://no-color.org), TERM=dumb,
// or w isn't a terminal.
func ColorEnabled(w io.Writer, disabled bool) bool {
	if disabled || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
