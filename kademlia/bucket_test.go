package kademlia

import (
	"sort"
	"testing"

	"github.com/libp2p/go-libp2p-xor/key"
	"github.com/libp2p/go-libp2p-xor/trie"
)

func randomTrie(count int, keySizeByte int) *trie.Trie {
	t := trie.New()
	for i := 0; i < count; i++ {
		t.Add(randomKey(keySizeByte))
	}
	return t
}

func TestClosestN(t *testing.T) {
	keySizeByte := 16
	root := randomTrie(100, keySizeByte)
	all := root.List()
	for count := 0; count <= 100; count += 10 {
		target := randomKey(keySizeByte)
		closest := ClosestN(target, root, count)
		if len(closest) != count {
			t.Fatalf("expected %d closest, found %d", count, len(closest))
		}
		sort.Slice(all, func(i, j int) bool {
			return string(key.Xor(all[i], target)) < string(key.Xor(all[j], target))
		})
		for i := range closest {
			if !key.Equal(closest[i], all[i]) {
				t.Errorf("wrong closest peer at offset %d: got %s, expected %s", i,
					closest[i], all[i])
			}
		}
	}
}

func closestTrivial(target key.Key, keys []key.Key, count int) []key.Key {
	sort.Slice(keys, func(i, j int) bool {
		return string(key.Xor(keys[i], target)) < string(key.Xor(keys[j], target))
	})
	return keys[:count]
}

// ensure the benchmark works.
var _x int

func BenchmarkClosestN(b *testing.B) {
	keySizeByte := 16
	root := randomTrie(100000, keySizeByte)
	count := 20
	target := randomKey(keySizeByte)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_x += len(ClosestN(target, root, count))
	}
}

func BenchmarkClosestTrivial(b *testing.B) {
	keySizeByte := 16
	root := randomTrie(100000, keySizeByte)
	keys := root.List()
	count := 20
	target := randomKey(keySizeByte)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_x += len(closestTrivial(target, keys, count))
	}
}

func TestBucketAtDepth(t *testing.T) {
	// node = 10000000 (bit0=1, bit1=0, bit2=0)
	node := key.ByteKey(0x80)
	// Contact sharing 0 bits with node (bit0=0): 00000000
	d0 := key.ByteKey(0x00)
	// Contact sharing 1 bit with node (bit0=1, bit1=1): 11000000
	d1 := key.ByteKey(0xc0)
	// Contact sharing 2 bits with node (bit0=1, bit1=0, bit2=1): 10100000
	d2 := key.ByteKey(0xa0)
	// Contact sharing 3+ bits with node (bit0=1, bit1=0, bit2=0): 10010000
	d3 := key.ByteKey(0x90)

	table := trie.FromKeys([]key.Key{d0, d1, d2, d3})

	got := BucketAtDepth(node, table, 2)
	if got == nil {
		t.Fatalf("expected non-nil bucket at depth 2")
	}
	keys := got.List()
	if len(keys) != 1 || !key.Equal(keys[0], d2) {
		t.Fatalf("BucketAtDepth(depth=2) got %v, want [%v]", keys, d2)
	}
}
