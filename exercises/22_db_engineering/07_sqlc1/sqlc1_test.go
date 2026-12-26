package sqlc1

import (
	"database/sql"
	_ "embed"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

func setup(t *testing.T) *Bank {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec(schema + `INSERT INTO accounts VALUES (1, 'Ada', 100), (2, 'Bob', 0);`)
	require.NoError(t, err)
	return NewBank(db)
}

func check(t *testing.T, b *Bank, ada, bob int64, journal int) {
	t.Helper()
	a1, err := b.q.GetAccount(t.Context(), 1)
	require.NoError(t, err)
	a2, err := b.q.GetAccount(t.Context(), 2)
	require.NoError(t, err)
	var n int
	require.NoError(t, b.db.QueryRow(`SELECT count(*) FROM journal`).Scan(&n))
	assert.Equal(t, []int64{ada, bob}, []int64{a1.Balance, a2.Balance}, "the balances of Ada and Bob")
	assert.Equal(t, journal, n, "lines in the journal")
}

func TestTransfer(t *testing.T) {
	b := setup(t)
	require.NoError(t, b.Transfer(t.Context(), 1, 2, 30))
	check(t, b, 70, 30, 1)
}

func TestRefused(t *testing.T) {
	b := setup(t)
	assert.ErrorIs(t, b.Transfer(t.Context(), 1, 2, 101), ErrRefused)
	check(t, b, 100, 0, 0)
	assert.ErrorIs(t, b.Transfer(t.Context(), 1, 99, 10), ErrRefused)
	check(t, b, 100, 0, 0)
	assert.Zero(t, b.db.Stats().InUse, "a transaction is still open")
}
