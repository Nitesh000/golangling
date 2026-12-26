// make_channel: Channels without channels
//
// A channel is no magic. The runtime's hchan is a ring buffer, a mutex and two lists
// of waiting goroutines: senders and receivers. You can build one from what sync
// has to offer.
//
// YOUR TASK: write a buffered channel. No `chan` allowed!
//
// Check it:  go run . check make_channel
// Stuck?     go run . hint make_channel

package makechannel

type Chan[T any] struct {
	// TODO
}

// Make returns a channel with room for capacity values, at least 1.
func Make[T any](capacity int) *Chan[T] {
	// TODO
	return &Chan[T]{}
}

// Send waits while the channel is full. On a closed channel it panics.
func (c *Chan[T]) Send(v T) {
	// TODO
}

// Recv waits for a value. When the channel is closed and empty, it returns the
// zero value and false.
func (c *Chan[T]) Recv() (v T, ok bool) {
	// TODO
	return v, false
}

// Close ends the channel. Closing it twice panics.
func (c *Chan[T]) Close() {
	// TODO
}
