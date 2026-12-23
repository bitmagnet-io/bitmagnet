package fts_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bitmagnet-io/bitmagnet/internal/database/fts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTsvector(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input   string
		wantTsv fts.Tsvector
		wantStr string
	}{
		{
			input: " 'a':1A bb:2b 'cc ccc':3C  'dD''Dd''':4D e a bb:5 ",
			wantTsv: fts.Tsvector{
				"a": {
					1: 'A',
				},
				"bb": {
					2: 'B',
					5: 'D',
				},
				"cc ccc": {
					3: 'C',
				},
				"dD'Dd'": {
					4: 'D',
				},
				"e": {},
			},
			wantStr: "'a':1A 'bb':2B,5 'cc ccc':3C 'dD''Dd''':4 'e'",
		},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()

			got, err := fts.ParseTsvector(test.input)

			require.NoError(t, err)
			assert.Equal(t, test.wantTsv, got)
			assert.Equal(t, test.wantStr, got.String())
		})
	}
}

func TestTsvectorAddTextPostgresLimits(t *testing.T) {
	t.Parallel()

	fileNames := func(format string, n int) string {
		names := make([]string, 0, n)
		for i := range n {
			names = append(names, fmt.Sprintf(format, i))
		}

		return strings.Join(names, " ")
	}

	tsv := fts.Tsvector{}
	tsv.AddText("title "+strings.Repeat("a", 2047), fts.TsvectorWeightA)
	assert.Len(t, tsv, 1, "a too long word is skipped")

	tsv.AddText(fileNames("file%06d", 100_000), fts.TsvectorWeightD)

	size := 0
	for lexeme, positions := range tsv {
		size += len(lexeme) + 3 + 2*len(positions)
	}

	assert.Contains(t, tsv, "title")
	assert.LessOrEqual(t, size, 1<<20-1)
	assert.Greater(t, size, 1_000_000)

	// repeated words only take space up to the last position
	tsv = fts.Tsvector{}
	tsv.AddText(fileNames("img%06d scan page", 70_000), fts.TsvectorWeightD)
	assert.Len(t, tsv, 70_002)
}
