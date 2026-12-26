package transactions

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func TestTransfer(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE accounts (name TEXT PRIMARY KEY, balance INTEGER); INSERT INTO accounts VALUES ('ada', 100), ('bob', 0)`)
	require.NoError(t, err)

	balances := func() (a, b int) {
		require.NoError(t, db.QueryRow(`SELECT balance FROM accounts WHERE name = 'ada'`).Scan(&a))
		require.NoError(t, db.QueryRow(`SELECT balance FROM accounts WHERE name = 'bob'`).Scan(&b))
		return
	}
	expect := func(wantA, wantB int, what string) {
		t.Helper()
		a, b := balances()
		assert.Equal(t, [2]int{wantA, wantB}, [2]int{a, b}, "balances after %s", what)
	}

	require.NoError(t, Transfer(t.Context(), db, "ada", "bob", 30))
	expect(70, 30, "transferring 30")
	assert.ErrorIs(t, Transfer(t.Context(), db, "ada", "bob", 71), ErrFunds)
	expect(70, 30, "a transfer that is too big")
	assert.ErrorIs(t, Transfer(t.Context(), db, "ada", "nobody", 10), ErrReceiver)
	expect(70, 30, "sending to nobody: the money must come back")
	assert.ErrorIs(t, Transfer(t.Context(), db, "nobody", "bob", 10), ErrFunds)
	expect(70, 30, "a transfer from nobody")
	require.NoError(t, Transfer(t.Context(), db, "ada", "bob", 70))
	expect(0, 100, "transferring the rest")
}
