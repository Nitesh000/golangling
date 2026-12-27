// In the style of sqlc's generated code. Normally you never edit such a file.

package sqlc1

import "context"

type Account struct {
	ID      int64
	Owner   string
	Balance int64
}

const getAccount = `SELECT id, owner, balance FROM accounts WHERE id = $1`

func (q *Queries) GetAccount(ctx context.Context, id int64) (Account, error) {
	row := q.db.QueryRowContext(ctx, getAccount, id)
	var i Account
	err := row.Scan(&i.ID, &i.Owner, &i.Balance)
	return i, err
}

const addBalance = `UPDATE accounts SET balance = balance + $1
WHERE id = $2 AND balance + $1 >= 0`

type AddBalanceParams struct {
	Amount int64
	ID     int64
}

func (q *Queries) AddBalance(ctx context.Context, arg AddBalanceParams) (int64, error) {
	result, err := q.db.ExecContext(ctx, addBalance, arg.Amount, arg.ID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

const addJournal = `INSERT INTO journal (from_id, to_id, amount) VALUES ($1, $2, $3)`

type AddJournalParams struct {
	FromID int64
	ToID   int64
	Amount int64
}

func (q *Queries) AddJournal(ctx context.Context, arg AddJournalParams) error {
	_, err := q.db.ExecContext(ctx, addJournal, arg.FromID, arg.ToID, arg.Amount)
	return err
}
