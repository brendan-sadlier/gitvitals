package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/brendan-sadlier/gitvitals/internal/testutil"
)

// repoState captures everything an analysis must not change.
type repoState struct {
	status string
	head   string
	index  string
}

func snapshot(t *testing.T, dir string) repoState {
	t.Helper()
	s := repoState{
		status: testutil.Git(t, dir, "status", "--porcelain=v1", "--untracked-files=all", "--ignored"),
	}
	if strings.TrimSpace(testutil.Git(t, dir, "rev-parse", "--verify", "--quiet", "HEAD^{commit}", "--")) != "" {
		s.head = testutil.Git(t, dir, "rev-parse", "HEAD")
	}
	if b, err := os.ReadFile(filepath.Join(dir, ".git", "index")); err == nil {
		sum := sha256.Sum256(b)
		s.index = hex.EncodeToString(sum[:])
	}
	return s
}

func TestAnalysisIsReadOnly(t *testing.T) {
	for _, fixture := range []string{testutil.FixtureClean, testutil.FixtureProblematic, testutil.FixtureMissingDocs} {
		t.Run(fixture, func(t *testing.T) {
			dir := testutil.Fixture(t, fixture)
			// Leave an untracked file and an unstaged edit so status isn't trivially empty.
			require.NoError(t, os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("x"), 0o600))
			before := snapshot(t, dir)

			for _, args := range [][]string{
				{"analyse", dir},
				{"hygiene", dir},
				{"analyse", dir, "--format", "json"},
				{"config", "show", dir},
			} {
				_, _ = execute(t, args...) // exit status doesn't matter here
			}

			assert.Equal(t, before, snapshot(t, dir), "analysis modified the repository")
			_, err := os.Stat(filepath.Join(dir, ".gitvitals.yml"))
			assert.True(t, os.IsNotExist(err), "no config file written")
		})
	}
}

func TestEdgeDetachedHead(t *testing.T) {
	dir := newRepo(t)
	testutil.Git(t, dir, "checkout", "-q", "--detach")
	out, err := execute(t, "analyse", dir, "--no-color")
	require.NoError(t, err)
	assert.Contains(t, out, "Branch:     HEAD detached at ")
}

func TestEdgeEmptyRepo(t *testing.T) {
	dir := testutil.NewRepo(t, nil)
	out, err := execute(t, "analyse", dir, "--no-color")
	require.NoError(t, err)
	assert.Contains(t, out, "Branch:     main")
	for _, id := range []string{"GV003", "GV004", "GV005"} {
		assert.Contains(t, out, id)
	}
}

func TestEdgeSpacesAndUnicodePaths(t *testing.T) {
	dir := testutil.NewRepo(t, map[string]string{
		"README.md":                  "x",
		"LICENSE":                    "x",
		".gitignore":                 "x",
		"dir with space/.env":        "SECRET=x",
		"données/ünïcödé/.env.local": "SECRET=x",
	})
	out, err := execute(t, "analyse", dir, "--no-color")
	require.NoError(t, err)
	assert.Contains(t, out, "Where: dir with space/.env")
	assert.Contains(t, out, "Where: données/ünïcödé/.env.local")
}

func TestEdgeSubmodule(t *testing.T) {
	sub := testutil.NewRepo(t, map[string]string{"README.md": "sub"})
	dir := newRepo(t)
	testutil.Git(t, dir, "-c", "protocol.file.allow=always", "submodule", "add", "-q", sub, "libs/sub")
	testutil.Git(t, dir, "-c", "commit.gpgsign=false", "commit", "-q", "-m", "add submodule")

	out, err := execute(t, "analyse", dir, "--no-color", "--format", "json")
	require.NoError(t, err, out)
	assert.Contains(t, out, `"errors": []`, "gitlink entries don't break scanners")

	// Running from inside the submodule analyses the submodule, not the parent.
	out, err = execute(t, "analyse", filepath.Join(dir, "libs", "sub"), "--format", "json")
	require.NoError(t, err)
	var doc struct {
		Repository string `json:"repository"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &doc), out)
	assert.True(t, strings.HasSuffix(filepath.ToSlash(doc.Repository), "/libs/sub"),
		"want submodule root, got %s", doc.Repository)
}

func TestEdgeWindowsSeparators(t *testing.T) {
	dir := testutil.NewRepo(t, map[string]string{
		"README.md": "x", "LICENSE": "x", ".gitignore": "x",
		"nested/deep/.env": "x",
	})
	cfg := filepath.Join(t.TempDir(), "c.yml")
	// Backslash patterns must work on every OS.
	require.NoError(t, os.WriteFile(cfg, []byte("version: 1\nexclusions:\n  paths: ['nested\\deep\\']\n"), 0o600))

	out, err := execute(t, "analyse", dir, "--config", cfg, "--no-color")
	require.NoError(t, err)
	assert.NotContains(t, out, "GV002")

	if runtime.GOOS == "windows" {
		out, err = execute(t, "analyse", strings.ReplaceAll(dir, `\`, "/"), "--no-color")
		require.NoError(t, err)
		assert.Contains(t, out, "GitVitals report")
	}
}
