package ktable

import (
	"net/netip"
	"sync"
	"testing"

	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol/dht/ktable/btree"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestHashPeer(i int) HashPeer {
	return HashPeer{
		Addr: netip.AddrPortFrom(netip.AddrFrom4([4]byte{10, byte(i >> 16), byte(i >> 8), byte(i)}), 6881),
	}
}

func TestGetHashOrClosestNodes_ReturnsSnapshot(t *testing.T) {
	t.Parallel()

	tbl := New(Params{NodeID: protocol.RandomNodeID()}).Table
	id := protocol.RandomNodeID()
	peer1 := newTestHashPeer(1)
	peer2 := newTestHashPeer(2)

	require.Equal(t, btree.PutAccepted, tbl.PutHash(id, []HashPeer{peer1}))

	res := tbl.GetHashOrClosestNodes(id)
	require.True(t, res.Found)

	require.Equal(t, btree.PutAlreadyExists, tbl.PutHash(id, []HashPeer{peer2}))

	// a result obtained before the second put must not observe it:
	assert.Equal(t, id, res.Hash.ID())
	assert.False(t, res.Hash.Dropped())
	assert.Equal(t, []HashPeer{peer1}, res.Hash.Peers())

	// a fresh query does:
	res = tbl.GetHashOrClosestNodes(id)
	require.True(t, res.Found)
	assert.ElementsMatch(t, []HashPeer{peer1, peer2}, res.Hash.Peers())
}

func TestGetHashOrClosestNodes_ConcurrentPutHash(t *testing.T) {
	t.Parallel()

	const iterations = 2000

	tbl := New(Params{NodeID: protocol.RandomNodeID()}).Table
	id := protocol.RandomNodeID()

	require.Equal(t, btree.PutAccepted, tbl.PutHash(id, []HashPeer{newTestHashPeer(0)}))

	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()

		for i := 1; i <= iterations; i++ {
			tbl.PutHash(id, []HashPeer{newTestHashPeer(i)})
		}
	}()

	go func() {
		defer wg.Done()

		for range iterations {
			res := tbl.GetHashOrClosestNodes(id)
			if res.Found {
				_ = res.Hash.Peers()
			}
		}
	}()

	wg.Wait()

	res := tbl.GetHashOrClosestNodes(id)
	require.True(t, res.Found)
	assert.Len(t, res.Hash.Peers(), iterations+1)
}
