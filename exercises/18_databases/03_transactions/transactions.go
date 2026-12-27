// transactions: All or nothing
//
// A transfer has two steps. If the program crashes between them, money
// vanishes. A transaction makes the steps one unit: both happen, or neither.
//
// YOUR TASK: write Transfer. Return ErrFunds if the sender has too little or
// doesn't exist, and ErrReceiver if the receiver doesn't exist. On any error
// all balances must be unchanged.
//
// Check it:  go run . check transactions
// Stuck?     go run . hint transactions

package transactions

import (
	"context"
	"database/sql"
	"errors"
)

var (
	ErrFunds    = errors.New("insufficient funds")
	ErrReceiver = errors.New("no such receiver")
)

func Transfer(ctx context.Context, db *sql.DB, from, to string, amount int) error {
	// TODO: this is dangerous!
	if _, err := db.ExecContext(ctx, `UPDATE accounts SET balance = balance - $1 WHERE name = $2`, amount, from); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `UPDATE accounts SET balance = balance + $1 WHERE name = $2`, amount, to)
	return err
}
