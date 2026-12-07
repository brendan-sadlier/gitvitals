package hygiene

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
	"github.com/brendan-sadlier/gitvitals/internal/git"
)

var envTemplateSuffixes = []string{"example", "sample", "template"}

// EnvFiles implements GV002. File contents are never read or printed.
type EnvFiles struct{ base }

// NewEnvFiles returns the GV002 scanner.
func NewEnvFiles() *EnvFiles { return &EnvFiles{base{config.RuleEnvFiles}} }

// Scan implements analyzer.Scanner.
func (s *EnvFiles) Scan(ctx context.Context, repo *git.Repository, cfg *config.Config) ([]findings.Finding, error) {
	if !s.enabled(cfg) {
		return nil, nil
	}
	files, err := scopedFiles(ctx, repo, cfg)
	if err != nil {
		return nil, err
	}
	var out []findings.Finding
	for _, f := range files {
		if !isEnvFile(f) {
			continue
		}
		out = append(out, s.newFinding(cfg, f,
			"Committed environment file",
			fmt.Sprintf("%s is tracked by git. Environment files often hold credentials, and anything committed stays in history.", f),
			"Stop tracking it with `git rm --cached`, add it to .gitignore, rotate any secrets it held, and commit a .env.example instead.",
		))
	}
	return out, nil
}

// isEnvFile matches .env and .env.* (case-insensitive) in any directory,
// except .env.example, .env.sample and .env.template.
func isEnvFile(p string) bool {
	name := strings.ToLower(path.Base(p))
	if name == ".env" {
		return true
	}
	rest, ok := strings.CutPrefix(name, ".env.")
	return ok && rest != "" && !slices.Contains(envTemplateSuffixes, rest)
}
