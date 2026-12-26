// vector_clocks: What time is it? (one possible solution)

package vectorclocks

import "maps"

type Clock map[string]int

type Order string

const (
	Before     Order = "before"
	After      Order = "after"
	Same       Order = "same"
	Concurrent Order = "concurrent" // a conflict: somebody has to decide
)

// Tick returns the clock after a new event on node. c itself doesn't change.
func (c Clock) Tick(node string) Clock {
	next := maps.Clone(c)
	if next == nil {
		next = Clock{}
	}
	next[node]++
	return next
}

// Receive returns the clock of node after it has received a message with the clock
// msg: it knows everything that both knew, plus this event itself.
func (c Clock) Receive(node string, msg Clock) Clock {
	next := c.Tick(node)
	for n, count := range msg {
		next[n] = max(next[n], count)
	}
	return next
}

// Compare tells how a relates to b.
func Compare(a, b Clock) Order {
	var lower, higher bool
	for n := range a {
		higher = higher || a[n] > b[n]
	}
	for n := range b {
		lower = lower || a[n] < b[n]
	}
	switch {
	case lower && higher:
		return Concurrent
	case lower:
		return Before
	case higher:
		return After
	}
	return Same
}
