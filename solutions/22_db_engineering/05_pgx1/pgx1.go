// pgx1: pgx: Postgres without a detour (one possible solution)

package pgx1

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
	rows, err := db.Query(ctx, `SELECT id, name, email FROM users WHERE name = $1 ORDER BY id`, name)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[User])
}

// Add stores a user and returns the new id. If the email exists already (error
// code 23505), it returns ErrEmailTaken.
func Add(ctx context.Context, db DB, name, email string) (int64, error) {
	var id int64
	err := db.QueryRow(ctx, `INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id`, name, email).Scan(&id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return 0, ErrEmailTaken
	}
	return id, err
}
