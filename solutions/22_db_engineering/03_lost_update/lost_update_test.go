package lostupdate

import (
	"database/sql"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func setup(t *testing.T, left int) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec(`CREATE TABLE events (id INTEGER PRIMARY KEY, left INTEGER); INSERT INTO events VALUES (1, ?), (2, 500)`, left)
	require.NoError(t, err)
	return db
}

func TestCrowd(t *testing.T) {
	db := setup(t, 10)
	var sold, refused atomic.Int32
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() {
			switch err := Buy(t.Context(), db, 1, 1); {
			case err == nil:
				sold.Add(1)
			case errors.Is(err, ErrSoldOut):
				refused.Add(1)
			default:
				t.Error(err)
			}
		})
	}
	wg.Wait()
	assert.EqualValues(t, 10, sold.Load(), "there were 10 tickets")
	assert.EqualValues(t, 30, refused.Load())
	var left, other int
	require.NoError(t, db.QueryRow(`SELECT left FROM events WHERE id = 1`).Scan(&left))
	require.NoError(t, db.QueryRow(`SELECT left FROM events WHERE id = 2`).Scan(&other))
	assert.Equal(t, 0, left)
	assert.Equal(t, 500, other, "another event was changed")
}

func TestNotEnough(t *testing.T) {
	db := setup(t, 3)
	assert.ErrorIs(t, Buy(t.Context(), db, 1, 4), ErrSoldOut)
	assert.NoError(t, Buy(t.Context(), db, 1, 3), "the refused order must not take tickets")
}
