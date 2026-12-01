// Package config loads, merges and validates .gitvitals.yml.
package config

import (
	"maps"
	"runtime"
	"slices"

	"github.com/brendan-sadlier/gitvitals/internal/findings"
)

// FileName is the name of the configuration file for gitvitals.
const FileName = ".gitvitals.yml"

// SupportedVersion is the only config schema version this build understands.
const SupportedVersion = 1

// Output formats.
const (
	FormatTerminal = "terminal"
	FormatJSON     = "json"
)

// SupportedFormats lists the valid values for reporting.format.
var SupportedFormats = []string{FormatTerminal, FormatJSON}

// Config is the root configuration.
type Config struct {
	Version    int             `yaml:"version"`
	Analysis   Analysis        `yaml:"analysis"`
	Rules      map[string]Rule `yaml:"rules"`
	Reporting  Reporting       `yaml:"reporting"`
	CI         CI              `yaml:"ci"`
	Exclusions Exclusions      `yaml:"exclusions"`
}

// Analysis holds runtime analysis settings.
type Analysis struct {
	Workers int `yaml:"workers"`
}

// Rule configures a single rule. Rule-specific options sit inline next to
// enabled and severity, for example `max_file_size_mb: 10`.
type Rule struct {
	Enabled  bool           `yaml:"enabled"`
	Severity string         `yaml:"severity"`
	Options  map[string]any `yaml:",inline"`
}

// Reporting controls output.
type Reporting struct {
	Format      string `yaml:"format"`
	MinSeverity string `yaml:"min_severity"`
	NoColor     bool   `yaml:"no_colour"`
}

// CI controls the exit-code threshold.
type CI struct {
	Enabled bool   `yaml:"enabled"`
	FailOn  string `yaml:"fail_on"`
}

// Exclusions lists repo-relative paths or globs to skip.
type Exclusions struct {
	Paths []string `yaml:"paths"`
}

// Default returns the built-in defaults.
func Default() *Config {
	rules := make(map[string]Rule, len(KnownRules))
	for id, spec := range KnownRules {
		rules[id] = Rule{
			Enabled:  true,
			Severity: spec.DefaultSeverity.String(),
			Options:  maps.Clone(spec.DefaultOptions),
		}
	}
	return &Config{
		Version:  SupportedVersion,
		Analysis: Analysis{Workers: max(1, min(runtime.NumCPU(), 8))},
		Rules:    rules,
		Reporting: Reporting{
			Format:      FormatTerminal,
			MinSeverity: findings.SeverityInfo.String(),
		},
		CI: CI{FailOn: findings.SeverityHigh.String()},
		Exclusions: Exclusions{Paths: []string{
			"vendor/", "node_modules/", ".git/",
		}},
	}
}

// RuleEnabled reports whether a rule is enabled. Unknown rules are disabled.
func (c *Config) RuleEnabled(id string) bool {
	r, ok := c.Rules[id]
	return ok && r.Enabled
}

// RuleSeverity returns the configured severity for a rule, falling back to
// the rule's default severity.
func (c *Config) RuleSeverity(id string) findings.Severity {
	if r, ok := c.Rules[id]; ok {
		if s, err := findings.ParseSeverity(r.Severity); err == nil {
			return s
		}
	}
	return KnownRules[id].DefaultSeverity
}

// Rule returns the rule config for id (the zero value if it isn't configured).
func (c *Config) Rule(id string) Rule { return c.Rules[id] }

// MinSeverity returns the display threshold.
func (c *Config) MinSeverity() findings.Severity {
	s, err := findings.ParseSeverity(c.Reporting.MinSeverity)
	if err != nil {
		return findings.SeverityInfo
	}
	return s
}

// FailOn returns the CI failure threshold.
func (c *Config) FailOn() findings.Severity {
	s, err := findings.ParseSeverity(c.CI.FailOn)
	if err != nil {
		return findings.SeverityHigh
	}
	return s
}

// Float returns a numeric rule option, or def if it is missing or not a number.
func (r Rule) Float(key string, def float64) float64 {
	if v, ok := toFloat(r.Options[key]); ok {
		return v
	}
	return def
}

// RuleIDs returns the configured rule IDs in sorted order.
func (c *Config) RuleIDs() []string { return slices.Sorted(maps.Keys(c.Rules)) }

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint64:
		return float64(n), true
	case float64:
		return n, true
	case float32:
		return float64(n), true
	default:
		return 0, false
	}
}
