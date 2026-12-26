// vector_clocks: What time is it?
//
// The clocks of two computers never agree completely, so "the newer time wins" loses
// data now and then. Often you don't need the time, but only the order: did this
// change know about that one?
//
// A vector clock counts the events per node. {ada: 2, bob: 1} means: I know about
// Ada's first two changes and Bob's first one.
//
// YOUR TASK: write the methods.
//
// Check it:  go run . check vector_clocks
// Stuck?     go run . hint vector_clocks

package vectorclocks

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
	// TODO
	return c
}

// Receive returns the clock of node after it has received a message with the clock
// msg: it knows everything that both knew, plus this event itself.
func (c Clock) Receive(node string, msg Clock) Clock {
	// TODO
	return c
}

// Compare tells how a relates to b.
func Compare(a, b Clock) Order {
	// TODO
	return Same
}
