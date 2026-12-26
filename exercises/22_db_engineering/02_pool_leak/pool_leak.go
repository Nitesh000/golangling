// pool_leak: Bug hunt: the database that stops answering
//
// After a few minutes this service hangs. No errors, no load, all queries just
// wait. db.Stats() says that every connection is in use. By whom?
//
// It is always wise to limit the pool. Without a limit your program can open
// more connections than the database can take:
//
//	db.SetMaxOpenConns(25)
//	db.SetMaxIdleConns(25)
//	db.SetConnMaxLifetime(5 * time.Minute)
//
// YOUR TASK: find the leak in FirstLong. Then make Catalog work with a single
// connection.
//
// Check it:  go run . check pool_leak
// Stuck?     go run . hint pool_leak

package poolleak

import (
	"context"
	"database/sql"
)

// FirstLong returns the first title with at least n characters, or "".
func FirstLong(ctx context.Context, db *sql.DB, n int) (string, error) {
	rows, err := db.QueryContext(ctx, `SELECT title FROM books ORDER BY id`)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return "", err
		}
		if len(title) >= n {
			return title, nil
		}
	}
	return "", rows.Err()
}

// Catalog returns lines like "Dune by Herbert", in the order of the ids.
func Catalog(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT title, author_id FROM books ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var title, author string
		var id int
		if err := rows.Scan(&title, &id); err != nil {
			return nil, err
		}
		if err := db.QueryRowContext(ctx, `SELECT name FROM authors WHERE id = ?`, id).Scan(&author); err != nil {
			return nil, err
		}
		out = append(out, title+" by "+author)
	}
	return out, rows.Err()
}
