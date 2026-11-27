package analyzer

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
	"github.com/brendan-sadlier/gitvitals/internal/git"
)

type fakeScanner struct {
	name string
	fn   func(ctx context.Context) ([]findings.Finding, error)
}

func (f fakeScanner) Name() string                { return f.name }
func (f fakeScanner) Category() findings.Category { return findings.CategoryHygiene }
func (f fakeScanner) Scan(ctx context.Context, _ *git.Repository, _ *config.Config) ([]findings.Finding, error) {
	return f.fn(ctx)
}

func testRepo(t *testing.T) *git.Repository {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	cmd := exec.Command("git", "-C", dir, "init", "-q", "-b", "main")
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	repo, err := git.Discover(t.Context(), dir)
	require.NoError(t, err)
	return repo
}

func returns(fs ...findings.Finding) func(context.Context) ([]findings.Finding, error) {
	return func(context.Context) ([]findings.Finding, error) { return fs, nil }
}

func TestRegistry(t *testing.T) {
	reg := NewRegistry()
	require.NoError(t, reg.Register(fakeScanner{name: "b", fn: returns()}))
	require.NoError(t, reg.Register(fakeScanner{name: "a", fn: returns()}))
	require.Error(t, reg.Register(fakeScanner{name: "a", fn: returns()}))
	require.Error(t, reg.Register(fakeScanner{name: " ", fn: returns()}))

	names := func() []string {
		var n []string
		for _, s := range reg.Enabled() {
			n = append(n, s.Name())
		}
		return n
	}
	assert.Equal(t, []string{"a", "b"}, names())
	require.NoError(t, reg.Disable("a"))
	assert.Equal(t, []string{"b"}, names())
	require.NoError(t, reg.Enable("a"))
	assert.Equal(t, []string{"a", "b"}, names())
	require.Error(t, reg.Disable("missing"))
}

func TestRunnerIsolatesErrorsAndPanics(t *testing.T) {
	repo := testRepo(t)
	reg := NewRegistry()
	require.NoError(t, reg.Register(fakeScanner{name: "ok", fn: returns(
		findings.Finding{RuleID: "GS003", Severity: findings.SeverityLow},
		findings.Finding{RuleID: "GS001", File: "x", Severity: findings.SeverityHigh},
	)}))
	require.NoError(t, reg.Register(fakeScanner{name: "fails", fn: func(context.Context) ([]findings.Finding, error) {
		return nil, errors.New("boom")
	}}))
	require.NoError(t, reg.Register(fakeScanner{name: "panics", fn: func(context.Context) ([]findings.Finding, error) {
		panic("kaboom")
	}}))

	res, err := NewRunner(reg).Run(t.Context(), repo, config.Default())
	require.NoError(t, err)

	require.Len(t, res.Findings, 2)
	assert.Equal(t, "GS001", res.Findings[0].RuleID, "sorted by severity desc")
	assert.NotEmpty(t, res.Findings[0].ID, "IDs are populated")
	assert.Equal(t, 2, res.Summary.Total)

	require.Len(t, res.ScannerErrors, 2)
	assert.Equal(t, "fails", res.ScannerErrors[0].Scanner)
	assert.Equal(t, "panics", res.ScannerErrors[1].Scanner)
	assert.Contains(t, res.ScannerErrors[1].Message, "kaboom")

	assert.Equal(t, repo.Root(), res.Repository)
	assert.Equal(t, "main", res.Branch)
}

func TestRunnerBoundsConcurrency(t *testing.T) {
	repo := testRepo(t)
	reg := NewRegistry()
	var active, peak atomic.Int32
	for _, n := range []string{"a", "b", "c", "d", "e", "f"} {
		require.NoError(t, reg.Register(fakeScanner{name: n, fn: func(context.Context) ([]findings.Finding, error) {
			cur := active.Add(1)
			for {
				p := peak.Load()
				if cur <= p || peak.CompareAndSwap(p, cur) {
					break
				}
			}
			time.Sleep(20 * time.Millisecond)
			active.Add(-1)
			return nil, nil
		}}))
	}
	cfg := config.Default()
	cfg.Analysis.Workers = 2
	_, err := NewRunner(reg).Run(t.Context(), repo, cfg)
	require.NoError(t, err)
	assert.LessOrEqual(t, peak.Load(), int32(2))
}

func TestRunnerHonoursCancellation(t *testing.T) {
	repo := testRepo(t)
	reg := NewRegistry()
	require.NoError(t, reg.Register(fakeScanner{name: "slow", fn: func(ctx context.Context) ([]findings.Finding, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}}))
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	_, err := NewRunner(reg).Run(ctx, repo, config.Default())
	require.ErrorIs(t, err, context.DeadlineExceeded)
}
