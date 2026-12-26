package gmpscheduler

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func start(s *Scheduler, p int, gs ...G) {
	for _, g := range gs {
		s.Go(p, g)
	}
}

func runs(s *Scheduler, p, n int) (out []G) {
	for range n {
		g, ok := s.Next(p)
		if !ok {
			return append(out, "-")
		}
		out = append(out, g)
	}
	return out
}

func TestLocalQueue(t *testing.T) {
	s := New(2)
	start(s, 0, "a", "b")
	start(s, 1, "x")
	assert.Equal(t, []G{"a", "b"}, runs(s, 0, 2))
	assert.Equal(t, []G{"x", "-"}, runs(s, 1, 2))
}

func TestOverflow(t *testing.T) {
	s := New(1)
	start(s, 0, "a", "b", "c", "d", "e") // a and b move to the global queue
	assert.Equal(t, []G{"c", "d", "e", "a", "b", "-"}, runs(s, 0, 6))
}

func TestGlobalBeforeStealing(t *testing.T) {
	s := New(2)
	start(s, 0, "a", "b", "c", "d", "e")
	assert.Equal(t, []G{"a", "b"}, runs(s, 1, 2), "the global queue comes first")
	assert.Equal(t, []G{"c"}, runs(s, 1, 1), "then work is stolen")
}

func TestStealing(t *testing.T) {
	s := New(4)
	start(s, 1, "x")
	start(s, 3, "a", "b", "c")
	assert.Equal(t, []G{"a"}, runs(s, 2, 1), "P2 looks at P3 first, then at P0 and P1")
	assert.Equal(t, []G{"c"}, runs(s, 3, 1), "half of the queue was stolen, rounded up")
	assert.Equal(t, []G{"b", "x", "-"}, runs(s, 2, 3), "P2 keeps b, and then steals from P1")
}

func TestFairness(t *testing.T) {
	s := New(1)
	start(s, 0, "starving", "x", "x", "x", "x") // the first two move to the global queue
	for i := 1; i <= 61; i++ {
		g, _ := s.Next(0) // runs one, and starts another one
		s.Go(0, "busy")
		if g == "starving" {
			assert.Equal(t, 61, i, "the global queue should get its turn at call 61")
			return
		}
	}
	t.Error("a busy P never looked at the global queue")
}
