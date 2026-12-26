package txretry

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
)

type fakeTx struct {
	db   *fakeDB
	done bool
}

type fakeDB struct {
	begun, committed, rolledBack int
	commitErrs                   []error
}

func (d *fakeDB) begin(context.Context) (Tx, error) { d.begun++; return &fakeTx{db: d}, nil }

func (t *fakeTx) Commit(context.Context) error {
	if len(t.db.commitErrs) > 0 {
		err := t.db.commitErrs[0]
		t.db.commitErrs = t.db.commitErrs[1:]
		return err
	}
	t.done = true
	t.db.committed++
	return nil
}

func (t *fakeTx) Rollback(context.Context) error {
	if !t.done {
		t.done = true
		t.db.rolledBack++
	}
	return nil
}

func pgErr(code string) error { return fmt.Errorf("saving the order: %w", &pgconn.PgError{Code: code}) }

func TestDeadlockThenSuccess(t *testing.T) {
	db := &fakeDB{commitErrs: []error{pgErr("40001")}}
	calls := 0
	err := RunTx(t.Context(), db.begin, 5, func(Tx) error {
		calls++
		if calls == 1 {
			return pgErr("40P01")
		}
		return nil
	})
	assert.NoError(t, err)
	assert.Equal(t, 3, calls, "a deadlock in fn, a failed commit, then success")
	assert.Equal(t, fakeDB{begun: 3, committed: 1, rolledBack: 2, commitErrs: []error{}}, *db, "each attempt needs a new transaction")
}

func TestGivesUp(t *testing.T) {
	db := &fakeDB{}
	err := RunTx(t.Context(), db.begin, 3, func(Tx) error { return pgErr("40P01") })
	assert.Error(t, err)
	assert.Equal(t, 3, db.begun)
	assert.Equal(t, 0, db.committed)
	assert.Equal(t, 3, db.rolledBack)
}

func TestOtherErrors(t *testing.T) {
	for _, bad := range []error{errors.New("no such product"), pgErr("23505")} {
		db := &fakeDB{}
		assert.Equal(t, bad, RunTx(t.Context(), db.begin, 3, func(Tx) error { return bad }))
		assert.Equal(t, 1, db.begun, "trying again doesn't help against %v", bad)
		assert.Equal(t, 1, db.rolledBack)
	}
}

func TestPanic(t *testing.T) {
	db := &fakeDB{}
	assert.Panics(t, func() { RunTx(t.Context(), db.begin, 3, func(Tx) error { panic("oops") }) })
	assert.Equal(t, 1, db.rolledBack, "the transaction stays open after a panic")
}
