// lost_update: Bug hunt: one ticket, two buyers
//
// The concert was sold out, and yet 30 people stood at the door with a valid
// ticket for a seat that was taken. The code checks how many tickets are left,
// so how is this possible?
//
// Databases offer several cures:
//
//	one statement     UPDATE ... WHERE seats >= $1        best if it's enough
//	pessimistic lock  SELECT ... FOR UPDATE               others have to wait
//	isolation         sql.LevelSerializable               retry when it fails
//	optimistic lock   a version column                    the next exercise
//
// YOUR TASK: repair Buy with the first one.
//
// Check it:  go run . check lost_update
// Stuck?     go run . hint lost_update

package lostupdate

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var ErrSoldOut = errors.New("sold out")

// Buy takes n tickets, or returns ErrSoldOut if there aren't enough.
func Buy(ctx context.Context, db *sql.DB, event, n int) error {
	var left int
	if err := db.QueryRowContext(ctx, `SELECT seats FROM events WHERE id = $1`, event).Scan(&left); err != nil {
		return err
	}
	if left < n {
		return ErrSoldOut
	}
	time.Sleep(time.Millisecond) // the credit card is checked
	_, err := db.ExecContext(ctx, `UPDATE events SET seats = $1 WHERE id = $2`, left-n, event)
	return err
}
