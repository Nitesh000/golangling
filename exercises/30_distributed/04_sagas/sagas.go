// sagas: Undo across services
//
// Booking a trip: flight, hotel, car, each in another service with its own database.
// There is no common transaction. If no car is left, the hotel and the flight have
// to be cancelled. A saga is a list of steps, and each has an action that makes
// it undone: not a rollback, but a new action like "cancel the booking".
//
// YOUR TASK: write Run.
//
// Check it:  go run . check sagas
// Stuck?     go run . hint sagas

package sagas

import (
	"context"
)

type Step struct {
	Name string
	Do   func(ctx context.Context) error
	Undo func(ctx context.Context) error // may be nil if there is nothing to undo
}

const undoAttempts = 3

// Run executes the steps in order. If one fails, or ctx is done before it starts,
// the completed steps are undone in reverse order, even if ctx is cancelled. Each
// Undo has up to 3 attempts. The error contains the name of the failed step, its
// error, and the names and errors of steps that couldn't be undone.
func Run(ctx context.Context, steps []Step) error {
	// TODO
	return nil
}
