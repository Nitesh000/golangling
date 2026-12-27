// sql1: database/sql: the basics
//
// database/sql is Go's common interface to all SQL databases. We use Postgres,
// the most popular one for Go services. golangling runs it in Docker for you.
// Its placeholders are $1, $2 and so on. (In MySQL and SQLite they are ?.)
//
// YOUR TASK: complete the store. The table exists already:
//
//	books(id BIGINT GENERATED ALWAYS AS IDENTITY, title TEXT, year INTEGER)
//
// Check it:  go run . check sql1
// Stuck?     go run . hint sql1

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
	// TODO
	return 0, nil
}

// Get returns one book, or ErrNotFound.
func (s *Store) Get(ctx context.Context, id int64) (Book, error) {
	// TODO
	return Book{}, nil
}

// Since returns the books from the given year on, oldest first.
func (s *Store) Since(ctx context.Context, year int) ([]Book, error) {
	// TODO
	return nil, nil
}

// Rename changes a title, or returns ErrNotFound.
func (s *Store) Rename(ctx context.Context, id int64, title string) error {
	// TODO
	return nil
}
