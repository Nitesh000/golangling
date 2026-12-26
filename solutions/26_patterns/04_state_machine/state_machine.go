// state_machine: Checkpoint: an order's life (one possible solution)

package statemachine

import (
	"errors"
	"fmt"
	"slices"
)

type (
	State string
	Event string
)

const (
	New       State = "new"
	Paid      State = "paid"
	Shipped   State = "shipped"
	Delivered State = "delivered"
	Cancelled State = "cancelled"
	Refunded  State = "refunded"

	Pay     Event = "pay"
	Ship    Event = "ship"
	Deliver Event = "deliver"
	Cancel  Event = "cancel"
	Return  Event = "return"
)

var ErrTransition = errors.New("transition not allowed")

// next is the diagram above, as data.
var next = map[State]map[Event]State{
	New:       {Pay: Paid, Cancel: Cancelled},
	Paid:      {Ship: Shipped, Cancel: Refunded},
	Shipped:   {Deliver: Delivered},
	Delivered: {Return: Refunded},
}

type Order struct {
	state   State
	history []State // all states so far, the current one last
}

func NewOrder() *Order { return &Order{state: New, history: []State{New}} }

func (o *Order) State() State { return o.state }

// Can reports whether ev is possible right now.
func (o *Order) Can(ev Event) bool {
	_, ok := next[o.state][ev]
	return ok
}

// Fire applies ev.
func (o *Order) Fire(ev Event) error {
	to, ok := next[o.state][ev]
	if !ok {
		return fmt.Errorf("%w: %s while %s", ErrTransition, ev, o.state)
	}
	o.state = to
	o.history = append(o.history, to)
	return nil
}

// History returns all states so far. The caller may change the slice.
func (o *Order) History() []State {
	return slices.Clone(o.history)
}
