package hygiene

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/brendan-sadlier/gitvitals/internal/analyzer"
	"github.com/brendan-sadlier/gitvitals/internal/config"
	"github.com/brendan-sadlier/gitvitals/internal/git"
	"github.com/brendan-sadlier/gitvitals/internal/testutil"
)

func TestFixtures(t *testing.T) {
	tests := []struct {
		fixture string
		want    []string
	}{
		{testutil.FixtureClean, []string{}},
		{testutil.FixtureMissingDocs, []string{"GV003|", "GV004|", "GV005|"}},
		{testutil.FixtureProblematic, []string{
			"GV001|assets/video.bin",
			"GV002|.env",
			"GV002|config/.env.production",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			repo, err := git.Discover(t.Context(), testutil.Fixture(t, tt.fixture))
			require.NoError(t, err)

			reg := analyzer.NewRegistry()
			for _, s := range Scanners() {
				require.NoError(t, reg.Register(s))
			}
			res, err := analyzer.NewRunner(reg).Run(t.Context(), repo, config.Default())
			require.NoError(t, err)
			assert.Empty(t, res.ScannerErrors)
			assert.ElementsMatch(t, tt.want, keys(res.Findings))
		})
	}
}
