// outbox: Save and tell, or neither
//
// A new order goes into the database, and an event goes to the message broker. What
// if the program dies between the two? The order exists, but nobody ships it. And
// the other way round the shop ships an order that doesn't exist.
//
// There is no transaction over both systems. The trick is to write the event into a
// table of the same database, the outbox, in the same transaction. A second
// process reads that table and passes the events on.
//
// YOUR TASK: write Place and Relay. The tables are
//
//	orders(id BIGINT GENERATED ALWAYS AS IDENTITY, product TEXT NOT NULL)
//	outbox(id BIGINT GENERATED ALWAYS AS IDENTITY, event TEXT NOT NULL, sent BOOLEAN DEFAULT false)
//
// Check it:  go run . check outbox
// Stuck?     go run . hint outbox

package outbox

import (
	"context"
	"database/sql"
)

// Place stores an order and the event "order 7 placed" (with its id).
func Place(ctx context.Context, db *sql.DB, product string) (id int64, err error) {
	// TODO
	return 0, nil
}

// Relay publishes all events that haven't been sent, in their order. If publish
// fails, it returns that error. This event and the ones after it are sent by the
// next call.
func Relay(ctx context.Context, db *sql.DB, publish func(event string) error) error {
	// TODO
	return nil
}
