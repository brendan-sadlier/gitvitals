package findings

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSeverityOrdering(t *testing.T) {
	all := AllSeverities()
	for i := 1; i < len(all); i++ {
		assert.True(t, all[i].AtLeast(all[i-1]), "%s >= %s", all[i], all[i-1])
		assert.False(t, all[i-1].AtLeast(all[i]), "%s < %s", all[i-1], all[i])
	}
	assert.True(t, SeverityHigh.AtLeast(SeverityHigh))
}

func TestParseSeverity(t *testing.T) {
	tests := []struct {
		in      string
		want    Severity
		wantErr bool
	}{
		{"info", SeverityInfo, false},
		{"LOW", SeverityLow, false},
		{" Medium ", SeverityMedium, false},
		{"high", SeverityHigh, false},
		{"critical", SeverityCritical, false},
		{"severe", 0, true},
		{"", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseSeverity(tt.in)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSeverityJSONRoundTrip(t *testing.T) {
	b, err := json.Marshal(SeverityHigh)
	require.NoError(t, err)
	assert.JSONEq(t, `"high"`, string(b))

	var s Severity
	require.NoError(t, json.Unmarshal([]byte(`"critical"`), &s))
	assert.Equal(t, SeverityCritical, s)
	require.Error(t, json.Unmarshal([]byte(`"nope"`), &s))
}
