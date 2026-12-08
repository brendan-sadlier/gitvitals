package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
}

func gitCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
	)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	return string(out)
}

// newRepo creates a temp git repo with the given files committed.
func newRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	requireGit(t)
	dir, err := filepath.EvalSymlinks(t.TempDir()) // macOS: /var -> /private/var
	require.NoError(t, err)
	gitCmd(t, dir, "init", "-q", "-b", "main")
	gitCmd(t, dir, "config", "commit.gpgsign", "false")
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
	}
	if len(files) > 0 {
		gitCmd(t, dir, "add", "-A")
		gitCmd(t, dir, "commit", "-q", "-m", "init")
	}
	return dir
}

func TestDiscover(t *testing.T) {
	dir := newRepo(t, map[string]string{"README.md": "hi", "sub dir/ü.txt": "x"})

	repo, err := Discover(t.Context(), filepath.Join(dir, "sub dir"))
	require.NoError(t, err)
	assert.Equal(t, dir, repo.Root())
	assert.Equal(t, "main", repo.Branch())

	files, err := repo.TrackedFiles(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"README.md", "sub dir/ü.txt"}, files)

	size, err := repo.FileSize("README.md")
	require.NoError(t, err)
	assert.EqualValues(t, 2, size)
}

func TestDiscoverEmptyRepo(t *testing.T) {
	dir := newRepo(t, nil)
	repo, err := Discover(t.Context(), dir)
	require.NoError(t, err)
	assert.Equal(t, "main", repo.Branch())
	files, err := repo.TrackedFiles(t.Context())
	require.NoError(t, err)
	assert.Empty(t, files)
}

func TestDiscoverDetachedHead(t *testing.T) {
	dir := newRepo(t, map[string]string{"a": "1"})
	gitCmd(t, dir, "checkout", "-q", "--detach")
	repo, err := Discover(t.Context(), dir)
	require.NoError(t, err)
	assert.Contains(t, repo.Branch(), "HEAD detached at ")
}

func TestDiscoverNotARepo(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	_, err := Discover(t.Context(), dir)
	require.ErrorIs(t, err, ErrNotRepository)
}

func TestTrackedFilesUseForwardSlashes(t *testing.T) {
	dir := newRepo(t, map[string]string{"a/b/c.txt": "x"})
	repo, err := Discover(t.Context(), dir)
	require.NoError(t, err)
	files, err := repo.TrackedFiles(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"a/b/c.txt"}, files)
	size, err := repo.FileSize("a/b/c.txt") // forward slashes accepted on Windows too
	require.NoError(t, err)
	assert.EqualValues(t, 1, size)
}

func TestDiscoverBareRepo(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	gitCmd(t, dir, "init", "-q", "--bare")
	_, err := Discover(t.Context(), dir)
	require.ErrorIs(t, err, ErrBareRepository)
}

func TestDiscoverMissingPath(t *testing.T) {
	requireGit(t)
	_, err := Discover(t.Context(), filepath.Join(t.TempDir(), "nope"))
	require.Error(t, err)
}

func TestDiscoverCancelled(t *testing.T) {
	dir := newRepo(t, map[string]string{"a": "1"})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := Discover(ctx, dir)
	require.Error(t, err)
}

func TestSafePathRejectsEscapes(t *testing.T) {
	dir := newRepo(t, map[string]string{"a": "1"})
	repo, err := Discover(t.Context(), dir)
	require.NoError(t, err)

	for _, p := range []string{"", "../x", "a/../../x", "/etc/passwd"} {
		_, err := repo.SafePath(p)
		assert.ErrorIs(t, err, ErrPathOutsideRepo, p)
	}
	_, err = repo.SafePath("a")
	assert.NoError(t, err)
}

func TestFileSizeDoesNotFollowSymlinkOutOfRepo(t *testing.T) {
	dir := newRepo(t, map[string]string{"a": "1"})
	outside := filepath.Join(t.TempDir(), "big")
	require.NoError(t, os.WriteFile(outside, make([]byte, 4096), 0o644))
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Skip("symlinks unsupported:", err)
	}
	repo, err := Discover(t.Context(), dir)
	require.NoError(t, err)
	size, err := repo.FileSize("link")
	require.NoError(t, err)
	assert.Less(t, size, int64(4096), "must report link size, not target size")
}
