package metainfo_test

import (
	"strings"
	"testing"

	mi "github.com/anacrolix/torrent/metainfo"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol/metainfo"
	"github.com/stretchr/testify/require"
)

func TestParseMetaInfoBytesRejectsInvalidInfo(t *testing.T) {
	t.Parallel()

	for _, input := range []string{
		"d2147483647:e",
		"d12:meta versioni2e4:name8:aaaaaaaae",
		"d9:file treed1:ad0:d6:lengthi1e11:pieces root1:xeee12:meta versioni2e4:name8:aaaaaaaa12:piece lengthi16384ee",
	} {
		info, err := metainfo.ParseMetaInfoBytes(protocol.ID(mi.HashBytes([]byte(input))), []byte(input))
		if err == nil {
			info.TotalLength()
		}

		require.Error(t, err, input)
	}
}

func TestParseMetaInfoBytesLimitsNesting(t *testing.T) {
	t.Parallel()

	for levels, wantErr := range map[int]bool{100: false, 200: true} {
		nested := strings.Repeat("l", levels) + strings.Repeat("e", levels)
		input := []byte("d6:lengthi1e4:name8:aaaaaaaa1:x" + nested + "e")
		_, err := metainfo.ParseMetaInfoBytes(protocol.ID(mi.HashBytes(input)), input)

		require.Equal(t, wantErr, err != nil, "%d levels: %v", levels, err)
	}
}
