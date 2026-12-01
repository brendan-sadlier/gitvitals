package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMatcher(t *testing.T) {
	m, err := NewMatcher([]string{
		"vendor/",
		"./build",
		"*.min.js",
		"docs/**/*.png",
		"gen/*/out/",
	})
	require.NoError(t, err)

	tests := []struct {
		path string
		want bool
	}{
		{"vendor/x/y.go", true},
		{"vendor", true},
		{"vendors/a.go", false},
		{"build", true},
		{"build/a.o", true},
		{"buildx/a.o", false},
		{"app.min.js", true},
		{"web/js/app.min.js", true},
		{"app.js", false},
		{"docs/a.png", true},
		{"docs/x/y/a.png", true},
		{"docs/a.jpg", false},
		{"gen/foo/out/a.txt", true},
		{"gen/foo/bar/out/a.txt", false},
		{`vendor\win\path.go`, true}, // Windows separators
		{"src/main.go", false},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			assert.Equal(t, tt.want, m.Match(tt.path))
		})
	}
}

func TestMatcherFilter(t *testing.T) {
	m, err := NewMatcher([]string{"vendor/"})
	require.NoError(t, err)
	assert.Equal(t, []string{"a.go", "b/c.go"}, m.Filter([]string{"a.go", "vendor/x.go", "b/c.go"}))
}

func TestMatcherInvalidPatterns(t *testing.T) {
	for _, p := range []string{"", "  ", "[abc", "../x"} {
		_, err := NewMatcher([]string{p})
		assert.Error(t, err, "%q", p)
	}
}

func TestNilMatcherMatchesNothing(t *testing.T) {
	var m *Matcher
	assert.False(t, m.Match("anything"))
}
