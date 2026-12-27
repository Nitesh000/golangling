// optimistic_lock: Somebody else was faster
//
// Two people edit the same wiki page. Locking it while somebody types would be
// annoying. Optimistic locking hopes that nothing happens, and notices if it
// does: each version has a number, and you can only save if the number is still
// the one you have seen.
//
// YOUR TASK: write Save and Edit.
//
// Check it:  go run . check optimistic_lock
// Stuck?     go run . hint optimistic_lock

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
	// TODO
	return nil
}

// Edit loads a page, changes its text, and saves it. After a conflict it tries
// again with the new text, until it works or ctx is done.
func Edit(ctx context.Context, db *sql.DB, id int, change func(text string) string) error {
	// TODO
	return nil
}
