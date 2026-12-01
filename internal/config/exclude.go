package config

import (
	"fmt"
	"path"
	"strings"
)

// Matcher decides whether a repo-relative path is excluded.
//
// Pattern forms:
//   - "dir/"          everything under dir
//   - "a/b.txt"       that exact path, or everything under it if it's a directory
//   - "*.log"         any file whose base name matches (no slash in the pattern)
//   - "docs/**/*.png" glob with ** matching zero or more segments
type Matcher struct {
	patterns []string
}

// NewMatcher compiles patterns. Invalid patterns return an error.
func NewMatcher(patterns []string) (*Matcher, error) {
	m := &Matcher{patterns: make([]string, 0, len(patterns))}
	for _, p := range patterns {
		if err := validatePattern(p); err != nil {
			return nil, fmt.Errorf("exclusion %q: %w", p, err)
		}
		m.patterns = append(m.patterns, normalise(p))
	}
	return m, nil
}

// Match reports whether rel is excluded.
func (m *Matcher) Match(rel string) bool {
	if m == nil {
		return false
	}
	p := normalise(rel)
	for _, pat := range m.patterns {
		if matchOne(pat, p) {
			return true
		}
	}
	return false
}

// Filter returns the paths that are not excluded, preserving order.
func (m *Matcher) Filter(paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		if !m.Match(p) {
			out = append(out, p)
		}
	}
	return out
}

func matchOne(pat, p string) bool {
	if dir, ok := strings.CutSuffix(pat, "/"); ok {
		if !hasMeta(dir) {
			return p == dir || strings.HasPrefix(p, dir+"/")
		}
		return globMatch(dir+"/**", p)
	}
	if !hasMeta(pat) {
		return p == pat || strings.HasPrefix(p, pat+"/")
	}
	if !strings.Contains(pat, "/") {
		ok, _ := path.Match(pat, path.Base(p))
		return ok
	}
	return globMatch(pat, p) || globMatch(pat+"/**", p)
}

func globMatch(pattern, name string) bool {
	return matchSegs(strings.Split(pattern, "/"), strings.Split(name, "/"))
}

func matchSegs(ps, ns []string) bool {
	for len(ps) > 0 {
		if ps[0] == "**" {
			if len(ps) == 1 {
				return true
			}
			for i := 0; i <= len(ns); i++ {
				if matchSegs(ps[1:], ns[i:]) {
					return true
				}
			}
			return false
		}
		if len(ns) == 0 {
			return false
		}
		if ok, _ := path.Match(ps[0], ns[0]); !ok {
			return false
		}
		ps, ns = ps[1:], ns[1:]
	}
	return len(ns) == 0
}

func validatePattern(p string) error {
	if strings.TrimSpace(p) == "" {
		return fmt.Errorf("pattern must not be empty")
	}
	n := normalise(p)
	if n == ".." || strings.HasPrefix(n, "../") {
		return fmt.Errorf("pattern must not escape the repository")
	}
	for _, seg := range strings.Split(strings.TrimSuffix(n, "/"), "/") {
		if seg == "**" {
			continue
		}
		if _, err := path.Match(seg, ""); err != nil {
			return fmt.Errorf("invalid glob: %w", err)
		}
	}
	return nil
}

func normalise(p string) string {
	p = strings.ReplaceAll(strings.TrimSpace(p), `\`, "/")
	trailing := strings.HasSuffix(p, "/")
	p = path.Clean(p)
	p = strings.TrimPrefix(p, "/")
	if p == "." {
		p = ""
	}
	if trailing && p != "" && !strings.HasSuffix(p, "/") {
		p += "/"
	}
	return p
}

func hasMeta(s string) bool { return strings.ContainsAny(s, "*?[") }
