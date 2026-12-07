package hygiene

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
	"github.com/brendan-sadlier/gitvitals/internal/git"
)

const defaultMaxFileSizeMB = 10

// LargeFiles implements GV001. It only stats files; contents are never read.
type LargeFiles struct{ base }

// NewLargeFiles returns the GV001 scanner.
func NewLargeFiles() *LargeFiles { return &LargeFiles{base{config.RuleLargeFiles}} }

// Scan implements analyzer.Scanner.
func (s *LargeFiles) Scan(ctx context.Context, repo *git.Repository, cfg *config.Config) ([]findings.Finding, error) {
	if !s.enabled(cfg) {
		return nil, nil
	}
	maxMB := cfg.Rule(s.id).Float(config.OptMaxFileSizeMB, defaultMaxFileSizeMB)
	limit := int64(maxMB * 1024 * 1024)

	files, err := scopedFiles(ctx, repo, cfg)
	if err != nil {
		return nil, err
	}
	var out []findings.Finding
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		size, err := repo.FileSize(f)
		if errors.Is(err, fs.ErrNotExist) {
			continue // tracked but deleted in the working tree
		}
		if err != nil {
			return nil, err
		}
		if size <= limit {
			continue
		}
		out = append(out, s.newFinding(cfg, f,
			"Large tracked file",
			fmt.Sprintf("%s is %s, above the %s limit. Large files bloat every clone and slow down fetches.",
				f, humanBytes(size), humanBytes(limit)),
			"Move it to Git LFS or external storage, or stop tracking it with `git rm --cached` and add it to .gitignore.",
		))
	}
	return out, nil
}
