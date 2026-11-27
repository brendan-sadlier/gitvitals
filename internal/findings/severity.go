// Package findings defines severities, findings and collections of findings
package findings

import (
	"fmt"
	"strings"
)

// Severity ranks how serious a finding is. Higher values are more severe
type Severity int

// Severity constants, from least to most severe
const (
	SeverityInfo Severity = iota
	SeverityLow
	SeverityMedium
	SeverityHigh
	SeverityCritical
)

var severityNames = [...]string{"info", "low", "medium", "high", "critical"}

// AllSeverities lists every severity from least to most severe
func AllSeverities() []Severity {
	return []Severity{SeverityInfo, SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical}
}

func (s Severity) String() string {
	if s.Valid() {
		return severityNames[s]
	}
	return fmt.Sprintf("severity(%d)", int(s))
}

// Valid reports whether s is a known severity
func (s Severity) Valid() bool {
	return s >= SeverityInfo && s <= SeverityCritical
}

// AtLeast reports whether s is equal to or more severe than minSeverity
func (s Severity) AtLeast(minSeverity Severity) bool {
	return s >= minSeverity
}

// ParseSeverity parses a severity name. Case and surrounding whitespace are ignored
func ParseSeverity(v string) (Severity, error) {
	norm := strings.ToLower(strings.TrimSpace(v))
	for i, name := range severityNames {
		if name == norm {
			return Severity(i), nil
		}
	}
	return SeverityInfo, fmt.Errorf("invalid severity %q (want one of %s", v, strings.Join(severityNames[:], ", "))
}

// MarshalText implements encoding.TextMarshaler (used by JSON and YAML)
func (s Severity) MarshalText() ([]byte, error) {
	if !s.Valid() {
		return nil, fmt.Errorf("invalid severity %d", int(s))
	}
	return []byte(s.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler (used by JSON and YAML)
func (s *Severity) UnmarshalText(b []byte) error {
	parsed, err := ParseSeverity(string(b))
	if err != nil {
		return err
	}
	*s = parsed
	return nil
}
