// sqlc1: sqlc: let SQL write your Go
//
// sqlc turns the idea of an ORM around. You write SQL, and it generates Go
// functions with the right types. Mistakes in the SQL appear when you generate,
// not when a customer clicks. You write query.sql:
//
//	-- name: GetAccount :one
//	SELECT id, owner, balance FROM accounts WHERE id = $1;
//
// and `sqlc generate` writes db.go and query.sql.go. They are in this folder,
// have a look at them.
//
// YOUR TASK: write Transfer with the generated functions.
//
// Check it:  go run . check sqlc1
// Stuck?     go run . hint sqlc1

package sqlc1

import (
	"context"
	"database/sql"
	"errors"
)

var ErrRefused = errors.New("unknown account or not enough money")

type Bank struct {
	db *sql.DB
	q  *Queries
}

func NewBank(db *sql.DB) *Bank { return &Bank{db: db, q: New(db)} }

// Transfer moves money and writes a line into the journal, all or nothing. It
// returns ErrRefused if an account is missing or doesn't have enough money.
func (b *Bank) Transfer(ctx context.Context, from, to, amount int64) error {
	// TODO
	return nil
}
