package server

import (
	"testing"

	"github.com/bitmagnet-io/bitmagnet/internal/protocol/dht"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecodeMsg(t *testing.T) {
	t.Parallel()

	msg, err := decodeMsg([]byte("d1:t2:aa1:y1:re"))
	require.NoError(t, err)
	assert.Equal(t, dht.Msg{T: "aa", Y: dht.YResponse}, msg)

	_, err = decodeMsg([]byte("d1:t2:aa1:y1:reXX"))
	require.Error(t, err, "trailing bytes")

	// would allocate 128 MiB
	_, err = decodeMsg([]byte("d1:t134217727:"))
	require.ErrorContains(t, err, "exceeds limit")
}

func TestHandleResponseDropsDuplicates(t *testing.T) {
	t.Parallel()

	ch := make(chan dht.RecvMsg, 1)
	s := &server{queries: map[string]chan dht.RecvMsg{"aa": ch}}

	for range 3 {
		s.handleResponse(dht.RecvMsg{Msg: dht.Msg{T: "aa"}})
	}

	assert.Len(t, ch, 1)
}
