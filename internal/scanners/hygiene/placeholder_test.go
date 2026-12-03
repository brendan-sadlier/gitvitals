package hygiene

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
	"github.com/brendan-sadlier/gitvitals/internal/git"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlaceholderCountsTrackedFiles(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	for _, f := range []string{"a.go", "vendor/x.go"} {
		p := filepath.Join(dir, filepath.FromSlash(f))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte("x"), 0o644))
	}
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	run("init", "-q", "-b", "main")
	run("add", "-A")

	repo, err := git.Discover(t.Context(), dir)
	require.NoError(t, err)

	got, err := NewPlaceholder().Scan(t.Context(), repo, config.Default()) // default excludes vendor/
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, PlaceholderRuleID, got[0].RuleID)
	assert.Equal(t, findings.SeverityInfo, got[0].Severity)
	assert.Contains(t, got[0].Description, "1 tracked file(s) inspected, 1 excluded")
}
