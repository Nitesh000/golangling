// sqlc1: sqlc: let SQL write your Go (one possible solution)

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
	tx, err := b.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	q := b.q.WithTx(tx)
	for _, p := range []AddBalanceParams{{Amount: -amount, ID: from}, {Amount: amount, ID: to}} {
		n, err := q.AddBalance(ctx, p)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrRefused
		}
	}
	if err := q.AddJournal(ctx, AddJournalParams{FromID: from, ToID: to, Amount: amount}); err != nil {
		return err
	}
	return tx.Commit()
}
