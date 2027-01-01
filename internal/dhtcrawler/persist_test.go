package dhtcrawler

import (
	"testing"

	"github.com/anacrolix/torrent/metainfo"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateTorrentModelLengths(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		info          metainfo.Info
		expectErr     bool
		expectedSize  uint
		expectedSizes []uint
	}{
		{
			name: "valid multi file",
			info: metainfo.Info{
				Name: "some torrent name",
				Files: []metainfo.FileInfo{
					{Length: 5000, Path: []string{"a"}},
					{Length: 1234, Path: []string{"b"}},
				},
			},
			expectedSize:  6234,
			expectedSizes: []uint{5000, 1234},
		},
		{
			name: "valid single file",
			info: metainfo.Info{
				Name:   "some torrent name",
				Length: 5000,
			},
			expectedSize:  5000,
			expectedSizes: []uint{},
		},
		{
			name: "negative file length",
			info: metainfo.Info{
				Name: "some torrent name",
				Files: []metainfo.FileInfo{
					{Length: 5000, Path: []string{"a"}},
					{Length: -1, Path: []string{"b"}},
				},
			},
			expectErr: true,
		},
		{
			name: "negative file length beyond the save files threshold",
			info: metainfo.Info{
				Name: "some torrent name",
				Files: []metainfo.FileInfo{
					{Length: 5000, Path: []string{"a"}},
					{Length: 5000, Path: []string{"b"}},
					{Length: -20000, Path: []string{"c"}},
				},
			},
			expectErr: true,
		},
		{
			name: "negative single file length",
			info: metainfo.Info{
				Name:   "some torrent name",
				Length: -1,
			},
			expectErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result, err := createTorrentModel(protocol.ID{1}, tc.info, false, 2)
			if tc.expectErr {
				require.Error(t, err)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.expectedSize, result.Size)

			sizes := make([]uint, 0, len(result.Files))
			for _, f := range result.Files {
				sizes = append(sizes, f.Size)
			}

			assert.Equal(t, tc.expectedSizes, sizes)
		})
	}
}
