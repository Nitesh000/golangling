// pool_leak: Bug hunt: the database that stops answering (one possible solution)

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
	defer rows.Close()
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
	rows, err := db.QueryContext(ctx, `
		SELECT b.title, a.name FROM books b JOIN authors a ON a.id = b.author_id ORDER BY b.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var title, author string
		if err := rows.Scan(&title, &author); err != nil {
			return nil, err
		}
		out = append(out, title+" by "+author)
	}
	return out, rows.Err()
}
