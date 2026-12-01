package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/brendan-sadlier/gitvitals/internal/findings"
)

// FieldError is a single validation problem.
type FieldError struct {
	Field   string
	Message string
}

func (e FieldError) Error() string { return e.Field + ": " + e.Message }

// ValidationError aggregates every validation problem found.
type ValidationError struct {
	Errors []FieldError
}

func (e *ValidationError) Error() string {
	lines := make([]string, len(e.Errors))
	for i, fe := range e.Errors {
		lines[i] = "  - " + fe.Error()
	}
	return fmt.Sprintf("%d configuration error(s):\n%s", len(e.Errors), strings.Join(lines, "\n"))
}

// Validate checks the whole config and returns *ValidationError listing
// every problem, or nil.
func (c *Config) Validate() error {
	var errs []FieldError
	add := func(field, format string, args ...any) {
		errs = append(errs, FieldError{Field: field, Message: fmt.Sprintf(format, args...)})
	}

	if c.Version != SupportedVersion {
		add("version", "unsupported version %d (supported: %d)", c.Version, SupportedVersion)
	}
	if c.Analysis.Workers < 1 {
		add("analysis.workers", "must be >= 1, got %d", c.Analysis.Workers)
	}

	for _, id := range slices.Sorted(maps.Keys(c.Rules)) {
		rule := c.Rules[id]
		base := "rules." + id
		spec, known := KnownRules[id]
		if !known {
			add(base, "unknown rule ID (known: %s)", strings.Join(slices.Sorted(maps.Keys(KnownRules)), ", "))
			continue
		}
		if _, err := findings.ParseSeverity(rule.Severity); err != nil {
			add(base+".severity", "%v", err)
		}
		for _, opt := range slices.Sorted(maps.Keys(rule.Options)) {
			check, ok := spec.Options[opt]
			if !ok {
				add(base+"."+opt, "unknown option for %s", id)
				continue
			}
			if err := check(rule.Options[opt]); err != nil {
				add(base+"."+opt, "%v", err)
			}
		}
	}

	if !slices.Contains(SupportedFormats, c.Reporting.Format) {
		add("reporting.format", "invalid format %q (want one of %s)", c.Reporting.Format, strings.Join(SupportedFormats, ", "))
	}
	if _, err := findings.ParseSeverity(c.Reporting.MinSeverity); err != nil {
		add("reporting.min_severity", "%v", err)
	}
	if _, err := findings.ParseSeverity(c.CI.FailOn); err != nil {
		add("ci.fail_on", "%v", err)
	}
	for i, p := range c.Exclusions.Paths {
		if err := validatePattern(p); err != nil {
			add(fmt.Sprintf("exclusions.paths[%d]", i), "%v", err)
		}
	}

	if len(errs) == 0 {
		return nil
	}
	return &ValidationError{Errors: errs}
}
