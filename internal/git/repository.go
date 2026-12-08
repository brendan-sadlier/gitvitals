// Package git provides a read-only interface to a discovered git repository.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// RepositoryError is returned when a repository cannot be discovered or used.
var (
	ErrGitNotFound     = errors.New("git executable not found in PATH; install git to use gitvitals")
	ErrNotRepository   = errors.New("not a git repository")
	ErrBareRepository  = errors.New("bare repositories are not supported")
	ErrPathOutsideRepo = errors.New("path escapes repository root")
)

// Repository is a discovered, non-bare git working tree.
type Repository struct {
	root   string
	branch string
	gitBin string
}

// Discover finds the repository containing path.
func Discover(ctx context.Context, path string) (*Repository, error) {
	gitBin, err := exec.LookPath("git")
	if err != nil {
		return nil, ErrGitNotFound
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve path %q: %w", path, err)
	}
	if fi, err := os.Stat(abs); err != nil {
		return nil, fmt.Errorf("open %q: %w", path, err)
	} else if !fi.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", path)
	}

	r := &Repository{gitBin: gitBin}

	bare, err := r.run(ctx, abs, "rev-parse", "--is-bare-repository")
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, abs)
	}

	if strings.TrimSpace(bare) == "true" {
		return nil, fmt.Errorf("%w: %s", ErrBareRepository, abs)
	}

	top, err := r.run(ctx, abs, "rev-parse", "--show-toplevel")
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, abs)
	}
	r.root = filepath.Clean(filepath.FromSlash(strings.TrimSpace(top)))

	r.branch, err = r.resolveBranch(ctx)
	if err != nil {
		return nil, err
	}
	return r, nil
}

// Root returns the absolute path of the working tree.
func (r *Repository) Root() string { return r.root }

// Branch returns the current branch, or "HEAD detached at <sha>" when detached.
func (r *Repository) Branch() string { return r.branch }

func (r *Repository) resolveBranch(ctx context.Context) (string, error) {
	// Works even in an empty repo with no commits.
	if out, err := r.run(ctx, r.root, "symbolic-ref", "--quiet", "--short", "HEAD"); err == nil {
		return strings.TrimSpace(out), nil
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	out, err := r.run(ctx, r.root, "rev-parse", "--short", "HEAD")
	if err != nil {
		return "", fmt.Errorf("resolve HEAD: %w", err)
	}
	return "HEAD detached at " + strings.TrimSpace(out), nil
}

// TrackedFiles returns repo-relative, forward-slash paths of all tracked files.
func (r *Repository) TrackedFiles(ctx context.Context) ([]string, error) {
	out, err := r.run(ctx, r.root, "ls-files", "-z", "--cached", "--full-name")
	if err != nil {
		return nil, fmt.Errorf("list tracked files: %w", err)
	}
	parts := strings.Split(out, "\x00")
	files := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			files = append(files, p)
		}
	}
	return files, nil
}

// FileSize returns the size in bytes of a tracked file. Symlinks are not
// followed: the size of the link itself is returned.
func (r *Repository) FileSize(rel string) (int64, error) {
	abs, err := r.SafePath(rel)
	if err != nil {
		return 0, err
	}
	fi, err := os.Lstat(abs)
	if err != nil {
		return 0, fmt.Errorf("stat %q: %w", rel, err)
	}
	return fi.Size(), nil
}

// SafePath converts a repo-relative path to an absolute path, rejecting any
// path that would resolve outside the repository root.
func (r *Repository) SafePath(rel string) (string, error) {
	if rel == "" || filepath.IsAbs(rel) || filepath.VolumeName(rel) != "" || strings.HasPrefix(rel, "/") {
		return "", fmt.Errorf("%w: %q", ErrPathOutsideRepo, rel)
	}
	abs := filepath.Join(r.root, filepath.FromSlash(rel))
	back, err := filepath.Rel(r.root, abs)
	if err != nil || back == ".." || strings.HasPrefix(back, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %q", ErrPathOutsideRepo, rel)
	}
	// Reject paths whose parent directories are symlinks pointing outside the root.
	if parent, err := filepath.EvalSymlinks(filepath.Dir(abs)); err == nil {
		rootReal, rerr := filepath.EvalSymlinks(r.root)
		if rerr == nil {
			if b, err := filepath.Rel(rootReal, parent); err != nil || b == ".." ||
				strings.HasPrefix(b, ".."+string(filepath.Separator)) {
				return "", fmt.Errorf("%w: %q", ErrPathOutsideRepo, rel)
			}
		}
	}
	return abs, nil
}

// run executes git with an argument list (never a shell) in dir.
func (r *Repository) run(ctx context.Context, dir string, args ...string) (string, error) {
	full := append([]string{"-C", dir}, args...)
	cmd := exec.CommandContext(ctx, r.gitBin, full...)
	cmd.Env = append(os.Environ(),
		"GIT_OPTIONAL_LOCKS=0", // never take index locks: we are read-only
		"GIT_TERMINAL_PROMPT=0",
		"LC_ALL=C",
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return "", ctxErr
		}
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}
