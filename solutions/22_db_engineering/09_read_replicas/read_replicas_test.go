package readreplicas

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type world struct {
	*Router
	now  time.Time
	sick map[string]bool
}

func newWorld() *world {
	w := &world{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), sick: map[string]bool{}}
	db := func(name string) *DB { return &DB{Name: name, Healthy: func() bool { return !w.sick[name] }} }
	w.Router = &Router{Primary: db("primary"), Replicas: []*DB{db("r1"), db("r2"), db("r3")},
		Lag: 5 * time.Second, Now: func() time.Time { return w.now }}
	return w
}

func (w *world) reads(t *testing.T, user string, n int) map[string]int {
	t.Helper()
	out := map[string]int{}
	for range n {
		db := w.Reader(user)
		require.NotNil(t, db)
		out[db.Name]++
	}
	return out
}

func TestReadsAreShared(t *testing.T) {
	assert.Equal(t, map[string]int{"r1": 2, "r2": 2, "r3": 2}, newWorld().reads(t, "ada", 6))
}

func TestReadYourOwnWrites(t *testing.T) {
	w := newWorld()
	require.NotNil(t, w.Writer("ada"))
	assert.Equal(t, "primary", w.Writer("ada").Name)
	assert.Equal(t, map[string]int{"primary": 3}, w.reads(t, "ada", 3), "Ada has just written")
	assert.NotContains(t, w.reads(t, "bob", 3), "primary", "Bob hasn't written anything")
	w.now = w.now.Add(5 * time.Second)
	assert.NotContains(t, w.reads(t, "ada", 3), "primary", "the change has reached the replicas by now")
}

func TestSickReplicas(t *testing.T) {
	w := newWorld()
	w.sick["r2"] = true
	assert.NotContains(t, w.reads(t, "ada", 9), "r2")
	w.sick["r1"], w.sick["r3"] = true, true
	assert.Equal(t, map[string]int{"primary": 2}, w.reads(t, "ada", 2), "no replica left")
	w.Replicas = nil
	assert.Equal(t, map[string]int{"primary": 1}, w.reads(t, "ada", 1))
}

func TestManyAtOnce(t *testing.T) {
	w := newWorld()
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			u := fmt.Sprint("user", i)
			w.Writer(u)
			w.Reader(u)
			w.Reader("guest")
		})
	}
	wg.Wait()
}
