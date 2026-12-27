// optimistic_lock: Somebody else was faster (one possible solution)

package optimisticlock

import (
	"context"
	"database/sql"
	"errors"
)

var ErrConflict = errors.New("the page was changed by somebody else")

type Page struct {
	ID      int
	Text    string
	Version int
}

func Load(ctx context.Context, db *sql.DB, id int) (Page, error) {
	p := Page{ID: id}
	err := db.QueryRowContext(ctx, `SELECT text, version FROM pages WHERE id = $1`, id).Scan(&p.Text, &p.Version)
	return p, err
}

// Save stores p.Text and raises the version by one. If the page has another
// version than p.Version by now, it changes nothing and returns ErrConflict.
func Save(ctx context.Context, db *sql.DB, p Page) error {
	res, err := db.ExecContext(ctx, `UPDATE pages SET text = $1, version = version + 1 WHERE id = $2 AND version = $3`,
		p.Text, p.ID, p.Version)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrConflict
	}
	return nil
}

// Edit loads a page, changes its text, and saves it. After a conflict it tries
// again with the new text, until it works or ctx is done.
func Edit(ctx context.Context, db *sql.DB, id int, change func(text string) string) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		p, err := Load(ctx, db, id)
		if err != nil {
			return err
		}
		p.Text = change(p.Text)
		if err := Save(ctx, db, p); !errors.Is(err, ErrConflict) {
			return err
		}
	}
}
