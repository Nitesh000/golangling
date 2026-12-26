package distributedqueue

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type world struct {
	*Queue
	now time.Time
}

func setup(jobs ...string) *world {
	w := &world{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	w.Queue = &Queue{Now: func() time.Time { return w.now }}
	for _, j := range jobs {
		w.Push(j, "payload of "+j)
	}
	return w
}

func (w *world) pass(d time.Duration) { w.now = w.now.Add(d) }

func (w *world) lease(t *testing.T, id string, attempt int) Lease {
	t.Helper()
	l, ok := w.Lease(30 * time.Second)
	require.True(t, ok, "expected the job %q", id)
	require.Equal(t, id, l.ID)
	require.Equal(t, "payload of "+id, l.Payload)
	require.Equal(t, attempt, l.Attempt)
	return l
}

func (w *world) nothing(t *testing.T) {
	t.Helper()
	l, ok := w.Lease(30 * time.Second)
	require.False(t, ok, "got the job %q, but nothing should be available", l.ID)
}

func TestHappyPath(t *testing.T) {
	w := setup("a", "b")
	a := w.lease(t, "a", 1)
	b := w.lease(t, "b", 1)
	w.nothing(t)
	assert.NoError(t, w.Ack(b))
	assert.NoError(t, w.Ack(a))
	assert.ErrorIs(t, w.Ack(a), ErrLost, "it was finished already")
	w.pass(time.Hour)
	w.nothing(t)
	w.Push("a", "payload of a")
	w.nothing(t) // the sender wasn't sure and pushed again
	assert.Empty(t, w.Dead())
}

func TestWorkerVanishes(t *testing.T) {
	w := setup("a")
	old := w.lease(t, "a", 1)
	w.pass(29 * time.Second)
	w.nothing(t)
	w.pass(time.Second)
	assert.ErrorIs(t, w.Ack(old), ErrLost, "too late, the lease has expired")
	fresh := w.lease(t, "a", 2)
	assert.ErrorIs(t, w.Ack(old), ErrLost, "the first worker woke up, but the job belongs to somebody else")
	assert.ErrorIs(t, w.Fail(old), ErrLost)
	assert.ErrorIs(t, w.Extend(old, time.Hour), ErrLost)
	assert.NoError(t, w.Ack(fresh))
}

func TestLongJob(t *testing.T) {
	w := setup("a")
	l := w.lease(t, "a", 1)
	for range 5 {
		w.pass(20 * time.Second)
		require.NoError(t, w.Extend(l, 30*time.Second))
		w.nothing(t)
	}
	assert.NoError(t, w.Ack(l))
}

func TestBackoffAndDeadLetters(t *testing.T) {
	w := setup("bad", "good")
	require.NoError(t, w.Fail(w.lease(t, "bad", 1)))
	require.NoError(t, w.Ack(w.lease(t, "good", 1))) // others don't have to wait
	w.pass(999 * time.Millisecond)
	w.nothing(t)
	w.pass(time.Millisecond)
	require.NoError(t, w.Fail(w.lease(t, "bad", 2)))
	w.pass(1999 * time.Millisecond)
	w.nothing(t)
	w.pass(time.Millisecond)
	require.NoError(t, w.Fail(w.lease(t, "bad", 3)))
	assert.Equal(t, []string{"bad"}, w.Dead())
	w.pass(time.Hour)
	w.nothing(t)
}

func TestPoison(t *testing.T) { // a job that kills every worker
	w := setup("poison", "good")
	for i := 1; i <= 3; i++ {
		w.lease(t, "poison", i)
		w.pass(30 * time.Second)
	}
	w.lease(t, "good", 1)
	assert.Equal(t, []string{"poison"}, w.Dead())
}
