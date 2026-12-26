package quorums

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type machine struct {
	mu   sync.Mutex
	down bool
	data map[string]Value
}

func (m *machine) Write(k string, v Value) error {
	time.Sleep(10 * time.Millisecond)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.down {
		return errors.New("unreachable")
	}
	if v.Version > m.data[k].Version {
		m.data[k] = v
	}
	return nil
}

func (m *machine) Read(k string) (Value, error) {
	time.Sleep(10 * time.Millisecond)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.down {
		return Value{}, errors.New("unreachable")
	}
	return m.data[k], nil
}

func setup() (*Store, []*machine) {
	s := &Store{W: 2, R: 2}
	var ms []*machine
	for range 3 {
		m := &machine{data: map[string]Value{}}
		ms = append(ms, m)
		s.Replicas = append(s.Replicas, m)
	}
	return s, ms
}

func TestOneFailure(t *testing.T) {
	s, ms := setup()
	assert.NoError(t, s.Put("k", Value{"old", 1}))
	ms[0].down = true
	assert.NoError(t, s.Put("k", Value{"new", 2}), "2 of 3 are enough")
	ms[0].down, ms[2].down = false, true // now only ONE of the two that are up has the new value
	v, err := s.Get("k")
	assert.NoError(t, err)
	assert.Equal(t, Value{"new", 2}, v)
	assert.Equal(t, Value{"new", 2}, ms[0].data["k"], "machine 0 has missed the write, and the read should repair it")
}

func TestNoQuorum(t *testing.T) {
	s, ms := setup()
	ms[0].down, ms[1].down = true, true
	assert.ErrorIs(t, s.Put("k", Value{"x", 1}), ErrNoQuorum)
	_, err := s.Get("k")
	assert.ErrorIs(t, err, ErrNoQuorum, "rather no answer than a wrong one")
}

func TestUnknownKey(t *testing.T) {
	s, _ := setup()
	v, err := s.Get("nothing")
	assert.NoError(t, err)
	assert.Zero(t, v)
}

func TestAtTheSameTime(t *testing.T) {
	s, _ := setup()
	start := time.Now()
	s.Put("k", Value{"x", 1})
	s.Get("k")
	assert.Less(t, time.Since(start), 45*time.Millisecond, "ask the replicas at the same time, not one after another")
}
