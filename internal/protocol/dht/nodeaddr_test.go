package dht

import (
	"testing"

	"github.com/anacrolix/torrent/bencode"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnmarshalNodeAddr(t *testing.T) {
	t.Parallel()

	var na NodeAddr

	require.NoError(t, na.UnmarshalBinary([]byte("\x01\x02\x03\x04\x05\x06")))
	assert.Equal(t, "1.2.3.4", na.IP.String())
}

func TestUnmarshalMsgWithShortNodeAddr(t *testing.T) {
	t.Parallel()

	for _, packet := range []string{
		"d2:ip0:1:t2:aa1:y1:qe",
		"d2:ip1:x1:t2:aa1:y1:qe",
		"d1:rd2:id20:aaaaaaaaaaaaaaaaaaaa6:valuesl0:ee1:t2:aa1:y1:re",
		"d1:rd2:id20:aaaaaaaaaaaaaaaaaaaa6:valuesl1:xee1:t2:aa1:y1:re",
	} {
		var msg Msg

		require.Error(t, bencode.Unmarshal([]byte(packet), &msg), packet)
	}
}
