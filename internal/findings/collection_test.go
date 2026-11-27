package findings

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func sample() Collection {
	return Collection{
		{RuleID: "GS003", Severity: SeverityLow},
		{RuleID: "GS001", File: "b.bin", Severity: SeverityHigh},
		{RuleID: "GS001", File: "a.bin", Severity: SeverityHigh},
		{RuleID: "GS002", File: ".env", Severity: SeverityCritical},
		{RuleID: "GS001", File: "a.bin", Line: 2, Severity: SeverityHigh},
		{RuleID: "GS005", Severity: SeverityInfo},
	}
}

func TestSortedIsDeterministic(t *testing.T) {
	got := sample().Sorted()
	want := []string{"GS002|.env|0", "GS001|a.bin|0", "GS001|a.bin|2", "GS001|b.bin|0", "GS003||0", "GS005||0"}
	keys := make([]string, len(got))
	for i, f := range got {
		keys[i] = f.RuleID + "|" + f.File + "|" + itoa(f.Line)
	}
	assert.Equal(t, want, keys)
	assert.Equal(t, got, sample().Sorted(), "sorting twice yields same order")
}

func TestSortedDoesNotMutate(t *testing.T) {
	c := sample()
	_ = c.Sorted()
	assert.Equal(t, sample(), c)
}

func TestFilter(t *testing.T) {
	got := sample().Filter(SeverityHigh)
	assert.Len(t, got, 4)
	for _, f := range got {
		assert.True(t, f.Severity.AtLeast(SeverityHigh))
	}
	assert.Len(t, sample().Filter(SeverityInfo), 6)
	assert.True(t, sample().HasAtLeast(SeverityCritical))
	assert.False(t, Collection{{Severity: SeverityLow}}.HasAtLeast(SeverityMedium))
}

func TestSummarise(t *testing.T) {
	s := sample().Summarise()
	assert.Equal(t, 6, s.Total)
	assert.Equal(t, 1, s.BySeverity[SeverityCritical])
	assert.Equal(t, 3, s.BySeverity[SeverityHigh])
	assert.Equal(t, 0, s.BySeverity[SeverityMedium])
	assert.Equal(t, 1, s.BySeverity[SeverityLow])
	assert.Equal(t, 1, s.BySeverity[SeverityInfo])
}

func TestNewIDStable(t *testing.T) {
	a := NewID("GS001", "a.bin", 0)
	assert.Equal(t, a, NewID("GS001", "a.bin", 0))
	assert.NotEqual(t, a, NewID("GS001", "a.bin", 1))
	assert.NotEqual(t, a, NewID("GS002", "a.bin", 0))
	assert.Len(t, a, 16)
}

func itoa(i int) string { return string(rune('0' + i)) } // single-digit test helper
