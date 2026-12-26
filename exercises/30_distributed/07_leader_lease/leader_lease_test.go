package leaderlease

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setup() (*Lease, func(time.Duration)) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return &Lease{TTL: 10 * time.Second, Now: func() time.Time { return now }}, func(d time.Duration) { now = now.Add(d) }
}

func acquire(t *testing.T, l *Lease, node string, want int) {
	t.Helper()
	token, err := l.Acquire(node)
	require.NoError(t, err)
	assert.Equal(t, want, token, "token of %s", node)
}

func TestLease(t *testing.T) {
	l, pass := setup()
	acquire(t, l, "a", 1)
	_, err := l.Acquire("b")
	assert.ErrorIs(t, err, ErrTaken)
	pass(8 * time.Second)
	acquire(t, l, "a", 1) // extended in time
	pass(8 * time.Second)
	_, err = l.Acquire("b")
	assert.ErrorIs(t, err, ErrTaken, "a has extended its lease")
	pass(2 * time.Second)
	acquire(t, l, "b", 2)
	_, err = l.Acquire("a")
	assert.ErrorIs(t, err, ErrTaken)
	pass(10 * time.Second)
	acquire(t, l, "b", 3) // expired in between, so this is a new term
}

func TestRelease(t *testing.T) {
	l, _ := setup()
	acquire(t, l, "a", 1)
	l.Release("b")
	_, err := l.Acquire("b")
	assert.ErrorIs(t, err, ErrTaken, "b can't release the lease of a")
	l.Release("a")
	acquire(t, l, "b", 2)
}

func TestSleepingLeader(t *testing.T) {
	l, pass := setup()
	var s Store
	old, err := l.Acquire("a")
	require.NoError(t, err)
	require.NoError(t, s.Write(old, "invoice 1 by a"))
	pass(15 * time.Second) // a sleeps
	next, err := l.Acquire("b")
	require.NoError(t, err)
	require.NoError(t, s.Write(next, "invoice 2 by b"))
	require.NoError(t, s.Write(next, "invoice 3 by b"))
	assert.ErrorIs(t, s.Write(old, "invoice 2 by a"), ErrStale, "a woke up and still thinks it is the leader")
	assert.Equal(t, []string{"invoice 1 by a", "invoice 2 by b", "invoice 3 by b"}, s.Data)
}
