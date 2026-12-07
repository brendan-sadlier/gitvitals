// Package testutil builds throwaway git repositories for tests
//
// Fixtures are defined in Go rather than as directories under testdata/ ,
// because nested .git directories can't be committed, and committing a real
// .env or an 11 MiB file into gitvitals itself would be a hygiene problem
package testutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fixture names (the plan's testdata fixtures)
const (
	FixtureClean       = "clean-repository"
	FixtureProblematic = "problematic-repository"
	FixtureMissingDocs = "missing-docs"
)

// LargeFileSize is just over the default GV001 limit (10 MiB)
const LargeFileSize = 11 << 20

func fixtures() map[string]map[string]string {
	return map[string]map[string]string{
		FixtureClean: {
			"README.md":    "# Clean\n",
			"LICENSE":      "MIT\n",
			".gitignore":   ".env\nbin/\n",
			".env.example": "API_KEY=\n",
			"main.go":      "package main\n",
		},
		FixtureProblematic: {
			"README.md":              "# Problematic\n",
			"LICENSE":                "MIT\n",
			".gitignore":             "bin/\n",
			".env":                   "API_KEY=dummy\n",
			"config/.env.production": "DB_PASSWORD=dummy\n",
			"vendor/.env":            "excluded by default config\n",
			"assets/video.bin":       strings.Repeat("x", LargeFileSize),
		},
		FixtureMissingDocs: {
			"main.go": "package main\n",
		},
	}
}

// RequireGit skips the test if git isn't installed.
func RequireGit(t testing.TB) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
}

// Git runs git in dir with an isolated config and fails the test on error.
func Git(t testing.TB, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

// NewRepo creates a repo on branch main. If files is non-empty they are
// written and committed; otherwise the repo has no commits.
func NewRepo(t testing.TB, files map[string]string) string {
	t.Helper()
	RequireGit(t)
	dir, err := filepath.EvalSymlinks(t.TempDir()) // macOS: /var -> /private/var
	if err != nil {
		t.Fatal(err)
	}
	Git(t, dir, "init", "-q", "-b", "main")
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if len(files) > 0 {
		Git(t, dir, "add", "-A")
		Git(t, dir, "-c", "commit.gpgsign=false", "commit", "-q", "-m", "fixture")
	}
	return dir
}

// Fixture builds the named fixture repo and returns its root.
func Fixture(t testing.TB, name string) string {
	t.Helper()
	files, ok := fixtures()[name]
	if !ok {
		t.Fatalf("unknown fixture %q", name)
	}
	return NewRepo(t, files)
}
