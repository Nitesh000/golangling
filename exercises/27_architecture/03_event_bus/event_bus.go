// event_bus: Something has happened
//
// When an order is placed, a mail goes out, the stock is updated and the statistics
// are counted. If the order calls all of them, it knows half the company. In an
// event-driven design it only says "an order was placed", in the past tense, and
// whoever is interested listens.
//
// The price: it is harder to see what happens after a click. So use events between
// parts of a system, and ordinary calls within one.
//
// YOUR TASK: write a bus with typed handlers.
//
// Check it:  go run . check event_bus
// Stuck?     go run . hint event_bus

package eventbus

import (
	"context"
)

type Bus struct {
	// TODO
}

// Subscribe registers a handler for all events of type E. All handlers are
// registered at the start of the program, so no lock is needed.
func Subscribe[E any](b *Bus, h func(ctx context.Context, event E) error) {
	// TODO
}

// Publish calls the handlers for this type of event, in the order of their
// registration. One that fails doesn't stop the others. The result contains all
// errors.
func (b *Bus) Publish(ctx context.Context, event any) error {
	// TODO
	return nil
}
