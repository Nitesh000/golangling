package garbagecollector

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCollect(t *testing.T) {
	h := Heap{
		1: {2, 3}, 2: {4}, 3: {4}, 4: nil, // reachable from 1
		5: {6}, 6: {5}, // a circle that nobody refers to
		7: {1}, // refers to something alive, but is garbage itself
		8: {8}, // a root that refers to itself
	}
	assert.Equal(t, []ID{5, 6, 7}, h.Collect([]ID{1, 8}))
	assert.Len(t, h, 5, "the garbage must be gone")
	assert.Empty(t, h.Collect([]ID{1, 8}), "the second time there is nothing to do")

	h[1] = []ID{2}
	assert.Equal(t, []ID{3}, h.Collect([]ID{1, 8}), "4 is still used by 2")
	assert.Len(t, h.Collect(nil), 4, "no roots, no life")
}

func TestLongList(t *testing.T) {
	const n = 300_000
	h := Heap{}
	for i := ID(0); i < n; i++ {
		h[i] = []ID{i + 1, max(0, i-1)}
	}
	h[n] = nil
	start := time.Now()
	assert.Empty(t, h.Collect([]ID{0}))
	assert.Less(t, time.Since(start), 5*time.Second, "is every object looked at only once?")
}
