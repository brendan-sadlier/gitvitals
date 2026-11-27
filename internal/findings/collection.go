package findings

import (
	"cmp"
	"slices"
)

// Collection represents an ordered set of findings.
type Collection []Finding

// Summary counts findings by severity
type Summary struct {
	Total      int              `json:"total"`
	BySeverity map[Severity]int `json:"by_severity"`
}

// Sorted returns a copy ordered by severity (desc), then rule, file, line and ID
func (c Collection) Sorted() Collection {
	out := slices.Clone(c)
	slices.SortStableFunc(out, compare)
	return out
}

func compare(a, b Finding) int {
	return cmp.Or(
		cmp.Compare(b.Severity, a.Severity), // most severe first
		cmp.Compare(a.RuleID, b.RuleID),
		cmp.Compare(a.File, b.File),
		cmp.Compare(a.Line, b.Line),
		cmp.Compare(a.ID, b.ID),
	)
}

// Filter returns the findings whose severity is at least minSeverity, preserving order
func (c Collection) Filter(minSeverity Severity) Collection {
	out := make(Collection, 0, len(c))
	for _, f := range c {
		if f.Severity.AtLeast(minSeverity) {
			out = append(out, f)
		}
	}
	return out
}

// HasAtLeast reports whether any findings meet the threshold
func (c Collection) HasAtLeast(threshold Severity) bool {
	return slices.ContainsFunc(c, func(f Finding) bool { return f.Severity.AtLeast(threshold) })
}

// Summarise counts findings by severity. Every known severity is present in the map, even if the count is zero.
func (c Collection) Summarise() Summary {
	s := Summary{
		Total:      len(c),
		BySeverity: make(map[Severity]int, len(severityNames)),
	}

	for _, sev := range AllSeverities() {
		s.BySeverity[sev] = 0
	}
	for _, f := range c {
		s.BySeverity[f.Severity]++
	}
	return s
}
