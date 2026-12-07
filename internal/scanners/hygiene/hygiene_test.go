package hygiene

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/brendan-sadlier/gitvitals/internal/analyzer"
	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
	"github.com/brendan-sadlier/gitvitals/internal/git"
	"github.com/brendan-sadlier/gitvitals/internal/testutil"
)

func scanDir(t *testing.T, s analyzer.Scanner, dir string, mutate func(*config.Config)) []findings.Finding {
	t.Helper()
	repo, err := git.Discover(t.Context(), dir)
	require.NoError(t, err)
	cfg := config.Default()
	if mutate != nil {
		mutate(cfg)
	}
	require.NoError(t, cfg.Validate())
	got, err := s.Scan(t.Context(), repo, cfg)
	require.NoError(t, err)
	return got
}

func scan(t *testing.T, s analyzer.Scanner, files map[string]string, mutate func(*config.Config)) []findings.Finding {
	t.Helper()
	return scanDir(t, s, testutil.NewRepo(t, files), mutate)
}

func keys(fs []findings.Finding) []string {
	out := make([]string, len(fs))
	for i, f := range fs {
		out[i] = f.RuleID + "|" + f.File
	}
	return out
}

func setRule(cfg *config.Config, id string, fn func(*config.Rule)) {
	r := cfg.Rules[id]
	fn(&r)
	cfg.Rules[id] = r
}

func TestLargeFiles(t *testing.T) {
	got := scan(t, NewLargeFiles(), map[string]string{
		"small.txt":      strings.Repeat("x", 100),
		"big.bin":        strings.Repeat("x", 3000),
		"vendor/big.bin": strings.Repeat("x", 3000), // excluded by default
	}, func(c *config.Config) {
		c.Rules[config.RuleLargeFiles].Options[config.OptMaxFileSizeMB] = 0.002 // ~2 KiB
	})

	assert.Equal(t, []string{"GV001|big.bin"}, keys(got))
	f := got[0]
	assert.Equal(t, findings.SeverityMedium, f.Severity)
	assert.Equal(t, findings.NewID("GV001", "big.bin", 0), f.ID)
	assert.Contains(t, f.Description, "2.9 KiB")
	assert.NotEmpty(t, f.Recommendation)
	assert.Equal(t, docsBaseURL+"gv001", f.DocsURL)
}

func TestLargeFilesDefaultThreshold(t *testing.T) {
	assert.Empty(t, scan(t, NewLargeFiles(), map[string]string{"a.bin": strings.Repeat("x", 4096)}, nil))
}

func TestLargeFilesSkipsDeletedWorkingTreeFiles(t *testing.T) {
	dir := testutil.NewRepo(t, map[string]string{"gone.bin": strings.Repeat("x", 3000)})
	require.NoError(t, os.Remove(filepath.Join(dir, "gone.bin")))
	got := scanDir(t, NewLargeFiles(), dir, func(c *config.Config) {
		c.Rules[config.RuleLargeFiles].Options[config.OptMaxFileSizeMB] = 0.001
	})
	assert.Empty(t, got)
}

func TestIsEnvFile(t *testing.T) {
	tests := map[string]bool{
		".env":             true,
		".env.local":       true,
		".env.production":  true,
		"app/.env":         true,
		".ENV":             true,
		".env.example":     false,
		".env.sample":      false,
		".env.template":    false,
		"app/.ENV.Example": false,
		".env.":            false,
		"env":              false,
		".envrc":           false,
		"config.env":       false,
		".environment":     false,
	}
	for p, want := range tests {
		assert.Equal(t, want, isEnvFile(p), p)
	}
}

func TestEnvFiles(t *testing.T) {
	got := scan(t, NewEnvFiles(), map[string]string{
		".env":           "SECRET=do-not-print",
		"app/.env.local": "x",
		".env.example":   "x",
		"vendor/.env":    "x", // excluded by default
		"main.go":        "package main",
	}, nil)
	assert.ElementsMatch(t, []string{"GV002|.env", "GV002|app/.env.local"}, keys(got))
	for _, f := range got {
		assert.Equal(t, findings.SeverityHigh, f.Severity)
		assert.NotContains(t, f.Description+f.Recommendation+f.Title, "do-not-print", "contents never printed")
	}
}

func TestMissingRootFiles(t *testing.T) {
	tests := []struct {
		name    string
		scanner analyzer.Scanner
		files   map[string]string
		missing bool
	}{
		{"readme md", NewMissingReadme(), map[string]string{"README.md": "x"}, false},
		{"readme lower rst", NewMissingReadme(), map[string]string{"readme.rst": "x"}, false},
		{"readme only nested", NewMissingReadme(), map[string]string{"docs/README.md": "x"}, true},
		{"license", NewMissingLicense(), map[string]string{"LICENSE": "x"}, false},
		{"licence txt", NewMissingLicense(), map[string]string{"LICENCE.txt": "x"}, false},
		{"copying", NewMissingLicense(), map[string]string{"COPYING": "x"}, false},
		{"license-mit", NewMissingLicense(), map[string]string{"LICENSE-MIT": "x"}, false},
		{"license missing", NewMissingLicense(), map[string]string{"main.go": "x"}, true},
		{"gitignore", NewMissingGitignore(), map[string]string{".gitignore": "x"}, false},
		{"gitignore nested only", NewMissingGitignore(), map[string]string{"sub/.gitignore": "x"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := scan(t, tt.scanner, tt.files, nil)
			if !tt.missing {
				assert.Empty(t, got)
				return
			}
			require.Len(t, got, 1)
			assert.Empty(t, got[0].File, "repo-level finding")
			assert.NotEmpty(t, got[0].Recommendation)
		})
	}
}

func TestEmptyRepoReportsMissingFiles(t *testing.T) {
	dir := testutil.NewRepo(t, nil)
	var all []findings.Finding
	for _, s := range Scanners() {
		all = append(all, scanDir(t, s, dir, nil)...)
	}
	assert.ElementsMatch(t, []string{"GV003|", "GV004|", "GV005|"}, keys(all))
}

func TestExclusionsDontHideRootFiles(t *testing.T) {
	got := scan(t, NewMissingReadme(), map[string]string{"README.md": "x"}, func(c *config.Config) {
		c.Exclusions.Paths = append(c.Exclusions.Paths, "*.md")
	})
	assert.Empty(t, got)
}

func TestSeverityOverride(t *testing.T) {
	got := scan(t, NewMissingReadme(), map[string]string{"main.go": "x"}, func(c *config.Config) {
		setRule(c, config.RuleMissingReadme, func(r *config.Rule) { r.Severity = "critical" })
	})
	require.Len(t, got, 1)
	assert.Equal(t, findings.SeverityCritical, got[0].Severity)
}

func TestDisabledRulesProduceNoFindings(t *testing.T) {
	dir := testutil.NewRepo(t, map[string]string{".env": "x", "big.bin": strings.Repeat("x", 3000)})
	for _, s := range Scanners() {
		t.Run(s.Name(), func(t *testing.T) {
			got := scanDir(t, s, dir, func(c *config.Config) {
				c.Rules[config.RuleLargeFiles].Options[config.OptMaxFileSizeMB] = 0.001
				for id := range config.KnownRules {
					setRule(c, id, func(r *config.Rule) { r.Enabled = false })
				}
			})
			assert.Empty(t, got)
		})
	}
}

func TestScannersRegisterCleanly(t *testing.T) {
	reg := analyzer.NewRegistry()
	for _, s := range Scanners() {
		require.NoError(t, reg.Register(s))
		assert.Equal(t, findings.CategoryHygiene, s.Category())
	}
	assert.Len(t, reg.Enabled(), len(config.KnownRules))
}

func TestHumanBytes(t *testing.T) {
	assert.Equal(t, "512 B", humanBytes(512))
	assert.Equal(t, "1.0 KiB", humanBytes(1024))
	assert.Equal(t, "10.0 MiB", humanBytes(10<<20))
}
