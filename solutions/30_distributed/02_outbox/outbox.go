// outbox: Save and tell, or neither (one possible solution)

package outbox

import (
	"context"
	"database/sql"
	"fmt"
)

// Place stores an order and the event "order 7 placed" (with its id).
func Place(ctx context.Context, db *sql.DB, product string) (id int64, err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if err := tx.QueryRowContext(ctx, `INSERT INTO orders (product) VALUES ($1) RETURNING id`, product).Scan(&id); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO outbox (event) VALUES ($1)`, fmt.Sprintf("order %d placed", id)); err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

// Relay publishes all events that haven't been sent, in their order. If publish
// fails, it returns that error. This event and the ones after it are sent by the
// next call.
func Relay(ctx context.Context, db *sql.DB, publish func(event string) error) error {
	type row struct {
		id    int64
		event string
	}
	rows, err := db.QueryContext(ctx, `SELECT id, event FROM outbox WHERE NOT sent ORDER BY id LIMIT 1000`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var todo []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.event); err != nil {
			return err
		}
		todo = append(todo, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, r := range todo {
		if err := publish(r.event); err != nil {
			return err
		}
		if _, err := db.ExecContext(ctx, `UPDATE outbox SET sent = true WHERE id = $1`, r.id); err != nil {
			return err
		}
	}
	return nil
}
