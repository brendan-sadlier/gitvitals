package analyzer

import (
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Registry holds scanners and their enabled state.
type Registry struct {
	mu       sync.RWMutex
	scanners map[string]Scanner
	disabled map[string]bool
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{scanners: map[string]Scanner{}, disabled: map[string]bool{}}
}

// Register adds a scanner. Names must be unique.
func (r *Registry) Register(s Scanner) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	name := s.Name()
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("scanner name must not be empty")
	}
	if _, dup := r.scanners[name]; dup {
		return fmt.Errorf("scanner %q already registered", name)
	}
	r.scanners[name] = s
	return nil
}

// Enable turns a registered scanner on.
func (r *Registry) Enable(name string) error { return r.setEnabled(name, true) }

// Disable turns a registered scanner off.
func (r *Registry) Disable(name string) error { return r.setEnabled(name, false) }

func (r *Registry) setEnabled(name string, on bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.scanners[name]; !ok {
		return fmt.Errorf("unknown scanner %q", name)
	}
	if on {
		delete(r.disabled, name)
	} else {
		r.disabled[name] = true
	}
	return nil
}

// Enabled returns enabled scanners sorted by name.
func (r *Registry) Enabled() []Scanner {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Scanner, 0, len(r.scanners))
	for name, s := range r.scanners {
		if !r.disabled[name] {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b Scanner) int { return strings.Compare(a.Name(), b.Name()) })
	return out
}
