package consistenthash

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

const keys = 10_000

func spread(r *Ring) (owner []string, count map[string]int) {
	count = map[string]int{}
	for i := range keys {
		s := r.Get(fmt.Sprint("key-", i))
		owner = append(owner, s)
		count[s]++
	}
	return owner, count
}

func TestRing(t *testing.T) {
	var r Ring
	assert.Equal(t, "", r.Get("x"))
	for i := range 5 {
		r.Add(fmt.Sprint("cache-", i))
	}
	before, count := spread(&r)
	assert.Len(t, count, 5)
	for s, n := range count {
		assert.InDelta(t, keys/5, n, 700, "%s has an unfair share", s)
	}

	r.Remove("cache-2")
	after, count := spread(&r)
	assert.NotContains(t, count, "cache-2")
	for i := range before {
		if before[i] != "cache-2" && before[i] != after[i] {
			t.Fatalf("key-%d moved from %s to %s, although both servers are fine", i, before[i], after[i])
		}
	}
	for s, n := range count {
		assert.InDelta(t, keys/4, n, 900, "%s has an unfair share after the failure", s)
	}

	r.Add("cache-2")
	again, _ := spread(&r)
	assert.Equal(t, before, again, "back to normal")
}

func TestOrderDoesntMatter(t *testing.T) {
	var a, b Ring
	a.Add("x")
	a.Add("y")
	b.Add("y")
	b.Add("x")
	oa, _ := spread(&a)
	ob, _ := spread(&b)
	assert.Equal(t, oa, ob, "all clients must agree, whatever order they learned the servers in")
}
