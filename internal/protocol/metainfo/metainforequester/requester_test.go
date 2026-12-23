package metainforequester

import (
	"bytes"
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pieceMessage(piece int, data []byte) []byte {
	body := append([]byte(fmt.Sprintf("\x14\x01d8:msg_typei1e5:piecei%dee", piece)), data...)

	return append(uintToBigEndian4(uint(len(body))), body...)
}

func TestReadAllPieces(t *testing.T) {
	t.Parallel()

	first, last := bytes.Repeat([]byte("a"), 16*1024), bytes.Repeat([]byte("b"), 100)
	got, err := readAllPieces(
		bytes.NewReader(append(pieceMessage(0, first), pieceMessage(1, last)...)),
		uint(len(first)+len(last)),
	)

	require.NoError(t, err)
	assert.Equal(t, append(first, last...), got)
}

func TestReadAllPiecesRejectsPieceOutOfRange(t *testing.T) {
	t.Parallel()

	for _, piece := range []int{1, -1, math.MaxInt} {
		_, err := readAllPieces(bytes.NewReader(pieceMessage(piece, make([]byte, 100))), 100)

		require.Error(t, err, piece)
	}
}

func TestReadExMessageRejectsLongMessage(t *testing.T) {
	t.Parallel()

	body := append([]byte("\x14\x00"), make([]byte, maxExMessageSize)...)
	_, err := readExMessage(bytes.NewReader(append(uintToBigEndian4(uint(len(body))), body...)))

	require.EqualError(t, err, "extension message is too long")
}
