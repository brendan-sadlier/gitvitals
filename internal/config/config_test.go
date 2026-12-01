package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/brendan-sadlier/gitvitals/internal/findings"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), FileName)
	require.NoError(t, os.WriteFile(p, []byte(body), 0o600))
	return p
}

func fieldsOf(t *testing.T, err error) []string {
	t.Helper()
	var ve *ValidationError
	require.True(t, errors.As(err, &ve), "want *ValidationError, got %v", err)
	out := make([]string, len(ve.Errors))
	for i, fe := range ve.Errors {
		out[i] = fe.Field
	}
	return out
}

func TestDefaultIsValid(t *testing.T) {
	cfg := Default()
	require.NoError(t, cfg.Validate())
	assert.Equal(t, SupportedVersion, cfg.Version)
	assert.GreaterOrEqual(t, cfg.Analysis.Workers, 1)
	assert.Equal(t, FormatTerminal, cfg.Reporting.Format)
	assert.Equal(t, findings.SeverityHigh, cfg.FailOn())
	for id, spec := range KnownRules {
		assert.True(t, cfg.RuleEnabled(id), id)
		assert.Equal(t, spec.DefaultSeverity, cfg.RuleSeverity(id), id)
	}
	assert.InDelta(t, 10.0, cfg.Rule(RuleLargeFiles).Float(OptMaxFileSizeMB, 0), 0)
}

func TestDefaultReturnsIndependentCopies(t *testing.T) {
	a := Default()
	a.Rules[RuleLargeFiles].Options[OptMaxFileSizeMB] = 99
	assert.InDelta(t, 10.0, Default().Rule(RuleLargeFiles).Float(OptMaxFileSizeMB, 0), 0)
}

func TestLoadMergesOnDefaults(t *testing.T) {
	p := writeConfig(t, `
version: 1
analysis:
  workers: 3
rules:
  GV001:
    max_file_size_mb: 25
  GV003:
    severity: medium
  GV004:
    enabled: false
ci:
  fail_on: critical
exclusions:
  paths: ["dist/", "*.min.js"]
`)
	cfg, err := Load(p)
	require.NoError(t, err)

	assert.Equal(t, 3, cfg.Analysis.Workers)
	assert.InDelta(t, 25.0, cfg.Rule(RuleLargeFiles).Float(OptMaxFileSizeMB, 0), 0)
	assert.True(t, cfg.RuleEnabled(RuleLargeFiles), "partial rule keeps enabled=true")
	assert.Equal(t, findings.SeverityMedium, cfg.RuleSeverity(RuleLargeFiles), "partial rule keeps default severity")
	assert.Equal(t, findings.SeverityMedium, cfg.RuleSeverity(RuleMissingReadme))
	assert.False(t, cfg.RuleEnabled(RuleMissingLicense))
	assert.True(t, cfg.RuleEnabled(RuleEnvFiles), "unmentioned rules stay enabled")
	assert.Equal(t, findings.SeverityCritical, cfg.FailOn())
	assert.Equal(t, FormatTerminal, cfg.Reporting.Format, "unset section keeps default")
	assert.Equal(t, []string{"dist/", "*.min.js"}, cfg.Exclusions.Paths)
}

func TestLoadEmptyFileGivesDefaults(t *testing.T) {
	cfg, err := Load(writeConfig(t, ""))
	require.NoError(t, err)
	assert.Equal(t, Default(), cfg)
}

func TestLoadRejectsUnknownKeys(t *testing.T) {
	for name, body := range map[string]string{
		"top level": "version: 1\nbogus: true\n",
		"nested":    "version: 1\nanalysis:\n  threads: 4\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Load(writeConfig(t, body))
			require.Error(t, err)
			assert.Contains(t, err.Error(), "not found")
		})
	}
}

func TestLoadRejectsMultipleDocuments(t *testing.T) {
	_, err := Load(writeConfig(t, "version: 1\n---\nversion: 1\n"))
	require.ErrorContains(t, err, "single YAML document")
}

func TestLoadMalformedYAML(t *testing.T) {
	_, err := Load(writeConfig(t, "version: [1\n"))
	require.Error(t, err)
}

func TestValidateCollectsAllErrors(t *testing.T) {
	p := writeConfig(t, `
version: 2
analysis:
  workers: 0
rules:
  GV001:
    severity: severe
    max_file_size_mb: -1
    colour: blue
  GV999:
    enabled: true
reporting:
  format: xml
  min_severity: loud
ci:
  fail_on: sometimes
exclusions:
  paths: ["[abc", "../outside"]
`)
	_, err := Load(p)
	require.Error(t, err)
	assert.ElementsMatch(t, []string{
		"version",
		"analysis.workers",
		"rules.GV001.severity",
		"rules.GV001.colour",
		"rules.GV001.max_file_size_mb",
		"rules.GV999",
		"reporting.format",
		"reporting.min_severity",
		"ci.fail_on",
		"exclusions.paths[0]",
		"exclusions.paths[1]",
	}, fieldsOf(t, err))
}

func TestLoadOptional(t *testing.T) {
	cfg, found, err := LoadOptional(filepath.Join(t.TempDir(), FileName))
	require.NoError(t, err)
	assert.False(t, found)
	assert.Equal(t, Default(), cfg)

	cfg, found, err = LoadOptional(writeConfig(t, "version: 1\nci:\n  fail_on: low\n"))
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, findings.SeverityLow, cfg.FailOn())

	_, _, err = LoadOptional(writeConfig(t, "nope: 1\n"))
	require.Error(t, err)
}

func TestApplyOverrides(t *testing.T) {
	cfg, err := Load(writeConfig(t, "version: 1\nreporting:\n  format: json\nanalysis:\n  workers: 2\n"))
	require.NoError(t, err)

	format, workers, sev, failOn, noColor := "terminal", 6, "high", "medium", true
	cfg.Apply(Overrides{Format: &format, Workers: &workers, MinSeverity: &sev, FailOn: &failOn, NoColor: &noColor})
	require.NoError(t, cfg.Validate())

	assert.Equal(t, "terminal", cfg.Reporting.Format, "flag beats file")
	assert.Equal(t, 6, cfg.Analysis.Workers)
	assert.Equal(t, findings.SeverityHigh, cfg.MinSeverity())
	assert.Equal(t, findings.SeverityMedium, cfg.FailOn())
	assert.True(t, cfg.CI.Enabled, "fail_on override implies CI")
	assert.True(t, cfg.Reporting.NoColor)
}

func TestApplyNilOverridesKeepsValues(t *testing.T) {
	cfg := Default()
	cfg.Apply(Overrides{})
	assert.Equal(t, Default(), cfg)
}

func TestApplyInvalidOverrideCaughtByValidate(t *testing.T) {
	cfg := Default()
	bad := "pdf"
	cfg.Apply(Overrides{Format: &bad})
	assert.Equal(t, []string{"reporting.format"}, fieldsOf(t, cfg.Validate()))
}

func TestMarshalRoundTrip(t *testing.T) {
	b, err := Default().Marshal()
	require.NoError(t, err)
	cfg, err := Load(writeConfig(t, string(b)))
	require.NoError(t, err)
	assert.Equal(t, Default().Reporting, cfg.Reporting)
	assert.InDelta(t, 10.0, cfg.Rule(RuleLargeFiles).Float(OptMaxFileSizeMB, 0), 0)
}

func TestYAMLDependencyAvailable(t *testing.T) {
	var v struct {
		Version int `yaml:"version"`
	}
	require.NoError(t, yaml.Unmarshal([]byte("version: 1"), &v))
	require.Equal(t, 1, v.Version)
	require.Equal(t, ".gitvitals.yml", FileName)
}
