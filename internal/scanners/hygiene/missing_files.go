package hygiene

import (
	"context"
	"strings"

	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
	"github.com/brendan-sadlier/gitvitals/internal/git"
)

// rootFileRule reports a finding when no tracked root file matches.
type rootFileRule struct {
	base
	title          string
	description    string
	recommendation string
	match          func(lowerName string) bool
}

// Scan implements analyzer.Scanner.
func (r *rootFileRule) Scan(ctx context.Context, repo *git.Repository, cfg *config.Config) ([]findings.Finding, error) {
	if !r.enabled(cfg) {
		return nil, nil
	}
	found, err := hasRootFile(ctx, repo, r.match)
	if err != nil || found {
		return nil, err
	}
	return []findings.Finding{r.newFinding(cfg, "", r.title, r.description, r.recommendation)}, nil
}

func hasAnyPrefix(s string, prefixes ...string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// NewMissingReadme returns the GV003 scanner (case-insensitive README* at the root).
func NewMissingReadme() *rootFileRule {
	return &rootFileRule{
		base:           base{config.RuleMissingReadme},
		title:          "Missing README",
		description:    "No README file is tracked at the repository root, so newcomers have no starting point.",
		recommendation: "Add a README.md describing what the project does, how to build it and how to contribute.",
		match:          func(n string) bool { return strings.HasPrefix(n, "readme") },
	}
}

// NewMissingLicense returns the GV004 scanner (LICENSE*, LICENCE*, COPYING*).
func NewMissingLicense() *rootFileRule {
	return &rootFileRule{
		base:           base{config.RuleMissingLicense},
		title:          "Missing LICENSE",
		description:    "No licence file is tracked at the repository root, so others can't tell whether they may use the code.",
		recommendation: "Add a LICENSE file. See https://choosealicense.com for help choosing one.",
		match:          func(n string) bool { return hasAnyPrefix(n, "license", "licence", "copying") },
	}
}

// NewMissingGitignore returns the GV005 scanner (.gitignore at the root).
func NewMissingGitignore() *rootFileRule {
	return &rootFileRule{
		base:           base{config.RuleMissingIgnore},
		title:          "Missing .gitignore",
		description:    "No .gitignore is tracked at the repository root, which makes it easy to commit build output, logs or secrets.",
		recommendation: "Add a .gitignore for your language and tools. See https://github.com/github/gitignore for templates.",
		match:          func(n string) bool { return n == ".gitignore" },
	}
}
