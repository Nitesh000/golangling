// tx_retry: Deadlock? Try again
//
// When two transactions wait for each other, the database ends one of them: a
// deadlock, code 40P01. With strict isolation it also ends transactions that
// got in each other's way, code 40001. Neither is a bug. The documentation says:
// run the WHOLE transaction again, because what you have read may be outdated.
//
// YOUR TASK: write RunTx.
//
// Check it:  go run . check tx_retry
// Stuck?     go run . hint tx_retry

package txretry

import (
	"context"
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
	// TODO
	return nil
}
