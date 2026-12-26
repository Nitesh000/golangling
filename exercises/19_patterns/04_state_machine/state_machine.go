// state_machine: Checkpoint: an order's life
//
// Checkpoint! Orders, subscriptions, support tickets: many business objects
// move through states, and most bugs are transitions that should never have
// been possible.
//
//	New      --Pay-->     Paid       --Ship-->    Shipped  --Deliver--> Delivered
//	New      --Cancel-->  Cancelled
//	Paid     --Cancel-->  Refunded
//	Delivered --Return--> Refunded
//
// YOUR TASK: write Fire, Can and History. A forbidden event returns an error
// wrapping ErrTransition that mentions the state and the event, and changes
// nothing.
//
// Check it:  go run . check state_machine
// Stuck?     go run . hint state_machine

package statemachine

import "errors"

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

// TODO: the table of transitions

type Order struct {
	state   State
	history []State // all states so far, the current one last
}

func NewOrder() *Order { return &Order{state: New, history: []State{New}} }

func (o *Order) State() State { return o.state }

// Can reports whether ev is possible right now.
func (o *Order) Can(ev Event) bool {
	// TODO
	return false
}

// Fire applies ev.
func (o *Order) Fire(ev Event) error {
	// TODO
	return nil
}

// History returns all states so far. The caller may change the slice.
func (o *Order) History() []State {
	// TODO
	return nil
}
