package findings

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
)

// Category groups related rules
type Category string

// Severity indicates the importance of a finding
const (
	CategoryHygiene         Category = "hygiene"
	CategorySecurity        Category = "security"
	CategoryHistory         Category = "history"
	CategoryMaintainability Category = "maintainability"
)

// Finding is single issue detected by a scanner
// File is a repo-relative with forward slashes; it is empty for repo-level findings
// Line is 1-based, or 0 when not applicable
type Finding struct {
	ID             string   `json:"id"`
	RuleID         string   `json:"rule_id"`
	Title          string   `json:"title"`
	Description    string   `json:"description"`
	Severity       Severity `json:"severity"`
	Category       Category `json:"category"`
	File           string   `json:"file,omitempty"`
	Line           int      `json:"line,omitempty"`
	Recommendation string   `json:"recommendation"`
	DocsURL        string   `json:"docs_url,omitempty"`
}

// NewID returns a stable identifier derived from the rule, file and line
func NewID(ruleID, file string, line int) string {
	h := sha256.New()
	h.Write([]byte(ruleID))
	h.Write([]byte{0})
	h.Write([]byte(file))
	h.Write([]byte{0})
	h.Write([]byte(strconv.Itoa(line)))
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// WithID returns a copy of f with ID populated if it was empty1
func (f Finding) WithID() Finding {
	if f.ID == "" {
		f.ID = NewID(f.RuleID, f.File, f.Line)
	}
	return f
}
