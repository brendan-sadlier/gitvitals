package config

import (
	"fmt"

	"github.com/brendan-sadlier/gitvitals/internal/findings"
)

// Rule IDs
const (
	RuleLargeFiles     = "GV001"
	RuleEnvFiles       = "GV002"
	RuleMissingReadme  = "GV003"
	RuleMissingLicense = "GV004"
	RuleMissingIgnore  = "GV005"
)

// OptMaxFileSizeMB is the GV001 size threshold option
const OptMaxFileSizeMB = "max_file_size_mb"

// RuleSpec describes a known rule and the options it accepts
type RuleSpec struct {
	DefaultSeverity findings.Severity
	DefaultOptions  map[string]any
	Options         map[string]func(any) error
}

// KnownRules is the registry of rule IDs that config accepts.
var KnownRules = map[string]RuleSpec{
	RuleLargeFiles: {
		DefaultSeverity: findings.SeverityMedium,
		DefaultOptions:  map[string]any{OptMaxFileSizeMB: 10},
		Options:         map[string]func(any) error{OptMaxFileSizeMB: positiveNumber},
	},
	RuleEnvFiles:       {DefaultSeverity: findings.SeverityHigh},
	RuleMissingReadme:  {DefaultSeverity: findings.SeverityLow},
	RuleMissingLicense: {DefaultSeverity: findings.SeverityLow},
	RuleMissingIgnore:  {DefaultSeverity: findings.SeverityMedium},
}

func positiveNumber(v any) error {
	f, ok := toFloat(v)
	if !ok {
		return fmt.Errorf("must be a number, got %T", v)
	}
	if f <= 0 {
		return fmt.Errorf("must be greater than 0, got %v", v)
	}
	return nil
}
