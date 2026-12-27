// lost_update: Bug hunt: one ticket, two buyers (one possible solution)

package lostupdate

import (
	"context"
	"database/sql"
	"errors"
)

var ErrSoldOut = errors.New("sold out")

// Buy takes n tickets, or returns ErrSoldOut if there aren't enough.
func Buy(ctx context.Context, db *sql.DB, event, n int) error {
	res, err := db.ExecContext(ctx, `UPDATE events SET seats = seats - $1 WHERE id = $2 AND seats >= $1`, n, event)
	if err != nil {
		return err
	}
	changed, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if changed == 0 {
		return ErrSoldOut
	}
	return nil
}
