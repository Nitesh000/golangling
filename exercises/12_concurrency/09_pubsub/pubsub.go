// pubsub: Checkpoint: a message hub
//
// Checkpoint! Chat rooms, live scores, notifications: one publisher, many
// subscribers who come and go.
//
// YOUR TASK: write the hub.
//
//	Subscribe  returns a channel with room for 8 messages, and a cancel
//	           function that ends the subscription and closes the channel.
//	           Calling cancel twice is harmless.
//	Publish    delivers to all current subscribers and never blocks: whoever
//	           has a full channel misses the message.
//	Close      ends all subscriptions and closes their channels.
//
// All methods may be called from many goroutines at once.
//
// Check it:  go run . check pubsub
// Stuck?     go run . hint pubsub

package pubsub

type Hub struct {
	// TODO
}

func NewHub() *Hub { return &Hub{} }

func (h *Hub) Subscribe() (messages <-chan string, cancel func()) {
	// TODO
	return nil, func() {}
}

func (h *Hub) Publish(msg string) {
	// TODO
}

func (h *Hub) Close() {
	// TODO
}
