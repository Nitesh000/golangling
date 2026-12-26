// event_bus: Something has happened (one possible solution)

package eventbus

import (
	"context"
	"errors"
	"reflect"
)

type Bus struct {
	handlers map[reflect.Type][]func(context.Context, any) error
}

// Subscribe registers a handler for all events of type E. All handlers are
// registered at the start of the program, so no lock is needed.
func Subscribe[E any](b *Bus, h func(ctx context.Context, event E) error) {
	if b.handlers == nil {
		b.handlers = map[reflect.Type][]func(context.Context, any) error{}
	}
	t := reflect.TypeFor[E]()
	b.handlers[t] = append(b.handlers[t], func(ctx context.Context, e any) error { return h(ctx, e.(E)) })
}

// Publish calls the handlers for this type of event, in the order of their
// registration. One that fails doesn't stop the others. The result contains all
// errors.
func (b *Bus) Publish(ctx context.Context, event any) error {
	var errs []error
	for _, h := range b.handlers[reflect.TypeOf(event)] {
		errs = append(errs, h(ctx, event))
	}
	return errors.Join(errs...) // nil errors are ignored
}
