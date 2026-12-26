// tx_retry: Deadlock? Try again (one possible solution)

package txretry

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type Tx interface {
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error // harmless after Commit
}

// RunTx runs fn in a transaction and commits it. If fn returns an error, the
// transaction is rolled back. After a deadlock (40P01) or a serialization
// failure (40001) it starts again, up to tries attempts in total. Other errors
// are returned at once.
func RunTx(ctx context.Context, begin func(context.Context) (Tx, error), tries int, fn func(Tx) error) error {
	var err error
	for range tries {
		if err = once(ctx, begin, fn); !retryable(err) {
			return err
		}
	}
	return err
}

func once(ctx context.Context, begin func(context.Context) (Tx, error), fn func(Tx) error) error {
	tx, err := begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // also when fn panics
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func retryable(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && (pgErr.Code == "40001" || pgErr.Code == "40P01")
}
