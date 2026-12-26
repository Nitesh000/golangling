// sql1: database/sql: the basics (one possible solution)

package sql1

import (
	"context"
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("book not found")

type Book struct {
	ID    int64
	Title string
	Year  int
}

type Store struct{ db *sql.DB }

// Add stores a book and returns its new id.
func (s *Store) Add(ctx context.Context, title string, year int) (int64, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO books (title, year) VALUES (?, ?)`, title, year)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Get returns one book, or ErrNotFound.
func (s *Store) Get(ctx context.Context, id int64) (Book, error) {
	var b Book
	err := s.db.QueryRowContext(ctx, `SELECT id, title, year FROM books WHERE id = ?`, id).Scan(&b.ID, &b.Title, &b.Year)
	if errors.Is(err, sql.ErrNoRows) {
		return Book{}, ErrNotFound
	}
	return b, err
}

// Since returns the books from the given year on, oldest first.
func (s *Store) Since(ctx context.Context, year int) ([]Book, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, title, year FROM books WHERE year >= ? ORDER BY year, id`, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Book
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Year); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err() // the loop also ends when the connection breaks
}

// Rename changes a title, or returns ErrNotFound.
func (s *Store) Rename(ctx context.Context, id int64, title string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE books SET title = ? WHERE id = ?`, title, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}
