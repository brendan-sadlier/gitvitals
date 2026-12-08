package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/git"
	"github.com/brendan-sadlier/gitvitals/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func execute(t *testing.T, args ...string) (string, error) {
	t.Helper()
	return executeCtx(t.Context(), args...)
}

func executeCtx(ctx context.Context, args ...string) (string, error) {
	cmd := NewRootCommand()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(ctx)
	return out.String(), err
}

func newRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "README.md"), []byte("hi"), 0o644))
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"add", "-A"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false",
			"commit", "-q", "-m", "init"},
	} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	return dir
}

func TestHelp(t *testing.T) {
	out, err := execute(t, "--help")
	require.NoError(t, err)
	for _, want := range []string{"analyse", "hygiene", "init", "config", "version", "--no-color", "--severity"} {
		assert.Contains(t, out, want)
	}
}

func TestVersion(t *testing.T) {
	out, err := execute(t, "version")
	require.NoError(t, err)
	assert.Regexp(t, `^gitvitals \S+ \(commit \S+, built \S+\)\n$`, out)
}

func TestAnalysePrintsReport(t *testing.T) {
	dir := newRepo(t)
	for _, sub := range []string{"analyse", "analyze", "hygiene"} {
		t.Run(sub, func(t *testing.T) {
			out, err := execute(t, sub, dir, "--no-color")
			require.NoError(t, err)
			assert.Contains(t, out, "GitVitals report")
			assert.Contains(t, out, "Branch:     main")
			assert.Contains(t, out, "GV004")
			assert.Contains(t, out, "GV005")
			assert.NotContains(t, out, "GV003")
			assert.NotContains(t, out, "\x1b[")
		})
	}
}

func TestAnalyseNotARepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	_, err := execute(t, "analyse", dir)
	require.ErrorIs(t, err, git.ErrNotRepository)
}

func TestAnalyseInvalidSeverityFlag(t *testing.T) {
	_, err := execute(t, "analyse", newRepo(t), "--severity", "loud")
	require.ErrorContains(t, err, "reporting.min_severity")
}

func TestAnalyseJSON(t *testing.T) {
	out, err := execute(t, "analyse", testutil.Fixture(t, testutil.FixtureProblematic), "--format", "json")
	require.NoError(t, err)

	var doc struct {
		SchemaVersion string `json:"schema_version"`
		Branch        string `json:"branch"`
		Findings      []struct {
			RuleID   string `json:"rule_id"`
			File     string `json:"file"`
			Severity string `json:"severity"`
		} `json:"findings"`
		Errors []any `json:"errors"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &doc), out)
	assert.Equal(t, "1", doc.SchemaVersion)
	assert.Equal(t, "main", doc.Branch)
	assert.Len(t, doc.Findings, 3)
	assert.Empty(t, doc.Errors)
	assert.NotContains(t, out, "\x1b[", "JSON never contains colour codes")
}

func TestAnalyseJSONSeverityFilter(t *testing.T) {
	out, err := execute(t, "analyse", testutil.Fixture(t, testutil.FixtureProblematic),
		"--format", "json", "--severity", "high")
	require.NoError(t, err)
	assert.NotContains(t, out, `"GV001"`)
	assert.Contains(t, out, `"GV002"`)
	assert.Contains(t, out, `"total": 3`)
}

func TestAnalyseInvalidFormat(t *testing.T) {
	_, err := execute(t, "analyse", newRepo(t), "--format", "xml")
	require.ErrorContains(t, err, "reporting.format")
}

func TestCIThreshold(t *testing.T) {
	problematic := testutil.Fixture(t, testutil.FixtureProblematic) // GV002 high, GV001 medium
	clean := testutil.Fixture(t, testutil.FixtureClean)

	tests := []struct {
		name          string
		args          []string
		wantThreshold bool
	}{
		{"no ci flag", []string{"analyse", problematic}, false},
		{"ci default high", []string{"analyse", problematic, "--ci"}, true},
		{"fail-on implies ci", []string{"analyse", problematic, "--fail-on", "critical"}, false},
		{"fail-on medium", []string{"analyse", problematic, "--fail-on", "medium"}, true},
		{"clean repo", []string{"analyse", clean, "--ci", "--fail-on", "info"}, false},
		{"severity filter does not affect threshold",
			[]string{"analyse", problematic, "--ci", "--severity", "critical"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := execute(t, tt.args...)
			if !tt.wantThreshold {
				require.NoError(t, err)
				return
			}
			var te *ThresholdError
			require.ErrorAs(t, err, &te)
			assert.NotEmpty(t, out, "report is written before the threshold error")
		})
	}
}

func TestCIThresholdFromConfigFile(t *testing.T) {
	dir := testutil.Fixture(t, testutil.FixtureProblematic)
	cfgPath := filepath.Join(t.TempDir(), "ci.yml")
	require.NoError(t, os.WriteFile(cfgPath, []byte("version: 1\nci:\n  enabled: true\n  fail_on: medium\n"), 0o600))

	_, err := execute(t, "analyse", dir, "--config", cfgPath)
	var te *ThresholdError
	require.ErrorAs(t, err, &te)
	assert.Equal(t, 3, te.Count, "two GV002 findings plus one GV001")
}

func TestInvalidFailOn(t *testing.T) {
	_, err := execute(t, "analyse", newRepo(t), "--fail-on", "sometimes")
	require.ErrorContains(t, err, "ci.fail_on")
}

func TestAnalyseCancelledContext(t *testing.T) {
	dir := newRepo(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := executeCtx(ctx, "analyse", dir)
	require.ErrorIs(t, err, context.Canceled)
}

func TestAnalyseFlagsOverrideRepoConfig(t *testing.T) {
	dir := newRepo(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, config.FileName),
		[]byte("version: 1\nreporting:\n  min_severity: high\n"), 0o644))

	out, err := execute(t, "analyse", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "No findings at or above high.", "file beats default")
	assert.Contains(t, out, "2 finding(s) below high hidden")

	out, err = execute(t, "analyse", dir, "--severity", "info")
	require.NoError(t, err)
	assert.Contains(t, out, "GV004", "flag beats file")
}

func TestAnalyseExplicitConfigMustExist(t *testing.T) {
	_, err := execute(t, "analyse", newRepo(t), "--config", filepath.Join(t.TempDir(), "missing.yml"))
	require.Error(t, err)
}

func TestAnalyseInvalidConfigFile(t *testing.T) {
	dir := newRepo(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, config.FileName), []byte("bogus: 1\n"), 0o644))
	_, err := execute(t, "analyse", dir)
	require.Error(t, err)
}

func TestInit(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, config.FileName)

	out, err := execute(t, "init", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "Wrote")
	cfg, err := config.Load(target)
	require.NoError(t, err, "written file is a valid config")
	assert.Equal(t, config.Default().Reporting, cfg.Reporting)

	require.NoError(t, os.WriteFile(target, []byte("custom"), 0o644))
	_, err = execute(t, "init", dir)
	require.ErrorContains(t, err, "already exists")
	b, _ := os.ReadFile(target)
	assert.Equal(t, "custom", string(b), "existing file untouched")

	_, err = execute(t, "init", dir, "--force")
	require.NoError(t, err)
	_, err = config.Load(target)
	require.NoError(t, err)
}

func TestConfigShow(t *testing.T) {
	dir := newRepo(t)
	out, err := execute(t, "config", "show", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "version: 1")
	assert.Contains(t, out, "format: terminal")

	out, err = execute(t, "config", "show", dir, "--format", "json", "--severity", "high")
	require.NoError(t, err)
	assert.Contains(t, out, "format: json")
	assert.Contains(t, out, "min_severity: high")
}

func TestAnalyseProblematicFixture(t *testing.T) {
	out, err := execute(t, "analyse", testutil.Fixture(t, testutil.FixtureProblematic), "--no-color")
	require.NoError(t, err)
	for _, want := range []string{
		"[HIGH] GV002", "Where: .env", "Where: config/.env.production",
		"[MEDIUM] GV001", "Where: assets/video.bin", "11.0 MiB",
	} {
		assert.Contains(t, out, want)
	}
	assert.NotContains(t, out, "API_KEY=dummy", ".env contents never printed")
	assert.NotContains(t, out, "vendor/.env", "default exclusions applied")
}
