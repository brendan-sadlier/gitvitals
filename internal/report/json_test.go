package report

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/brendan-sadlier/gitvitals/internal/analyzer"
	"github.com/brendan-sadlier/gitvitals/internal/findings"
)

var update = flag.Bool("update", false, "rewrite golden files")

func renderJSON(t *testing.T, res *analyzer.AnalysisResult, opts Options) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, NewJSON(opts).Render(&buf, res))
	return buf.Bytes()
}

func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		require.NoError(t, os.MkdirAll("testdata", 0o750))
		require.NoError(t, os.WriteFile(path, got, 0o600))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "run `go test ./internal/report -update` to create %s", path)
	assert.Equal(t, string(want), string(got))
}

func TestJSONGolden(t *testing.T) {
	golden(t, "report.golden.json", renderJSON(t, sampleResult(), Options{}))
}

func TestJSONGoldenFiltered(t *testing.T) {
	golden(t, "report_high.golden.json", renderJSON(t, sampleResult(), Options{MinSeverity: findings.SeverityHigh}))
}

func TestJSONEmptyResultUsesEmptyArrays(t *testing.T) {
	res := &analyzer.AnalysisResult{Repository: "/r", Branch: "main", Summary: findings.Collection{}.Summarise()}
	out := string(renderJSON(t, res, Options{}))
	assert.Contains(t, out, `"findings": []`)
	assert.Contains(t, out, `"errors": []`)
	assert.NotContains(t, out, "null")
}

func TestJSONIsStable(t *testing.T) {
	a := renderJSON(t, sampleResult(), Options{})
	b := renderJSON(t, sampleResult(), Options{})
	assert.Equal(t, a, b)
}

func TestJSONSchema(t *testing.T) {
	var doc map[string]any
	require.NoError(t, json.Unmarshal(renderJSON(t, sampleResult(), Options{MinSeverity: findings.SeverityHigh}), &doc))

	assert.Equal(t, SchemaVersion, doc["schema_version"])
	assert.Equal(t, "/tmp/repo", doc["repository"])
	assert.Equal(t, "main", doc["branch"])
	assert.EqualValues(t, 1234, doc["duration_ms"])

	summary := doc["summary"].(map[string]any)
	assert.EqualValues(t, 3, summary["total"], "summary counts everything")
	assert.EqualValues(t, 1, summary["shown"])

	fs := doc["findings"].([]any)
	require.Len(t, fs, 1)
	f := fs[0].(map[string]any)
	assert.Equal(t, "GV002", f["rule_id"])
	assert.Equal(t, "high", f["severity"])

	errs := doc["errors"].([]any)
	require.Len(t, errs, 1)
	assert.Equal(t, "panic: boom", errs[0].(map[string]any)["message"], "stack trace dropped")
}

func TestNewRendererJSON(t *testing.T) {
	r, err := New("json", Options{})
	require.NoError(t, err)
	assert.IsType(t, &JSON{}, r)
}
