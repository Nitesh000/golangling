// pgx1: pgx: Postgres without a detour
//
// PostgreSQL is the most popular database for Go services, and pgx is its best
// driver. You can use it through database/sql, or directly like here, which is
// faster and knows Postgres types.
//
//	pool, err := pgxpool.New(ctx, "postgres://user:password@localhost/shop")
//
// The tests replace the database by pgxmock, so you need no Postgres here. They
// check the SQL that you send.
//
// YOUR TASK: write Find and Add. The table is users(id, name, email).
//
// Check it:  go run . check pgx1
// Stuck?     go run . hint pgx1

package pgx1

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var ErrEmailTaken = errors.New("email is taken already")

type User struct {
	ID    int64
	Name  string
	Email string
}

// DB is what we need from a pool, a connection or a transaction.
type DB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Find returns the users with this name, ordered by id.
func Find(ctx context.Context, db DB, name string) ([]User, error) {
	// TODO
	return nil, nil
}

// Add stores a user and returns the new id. If the email exists already (error
// code 23505), it returns ErrEmailTaken.
func Add(ctx context.Context, db DB, name, email string) (int64, error) {
	// TODO
	return 0, nil
}
