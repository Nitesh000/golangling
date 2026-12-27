package outbox

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Nitesh000/golangling/internal/pgtest"
)

func setup(t *testing.T) (context.Context, *sql.DB) {
	t.Helper()
	db := pgtest.Open(t)
	db.SetMaxOpenConns(1)
	_, err := db.Exec(`CREATE TABLE orders (id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, product TEXT NOT NULL);
		CREATE TABLE outbox (id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, event TEXT NOT NULL, sent BOOLEAN NOT NULL DEFAULT false);`)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	t.Cleanup(cancel)
	return ctx, db
}

func count(t *testing.T, db *sql.DB, table string) (n int) {
	t.Helper()
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM `+table).Scan(&n))
	return n
}

func TestPlaceAndRelay(t *testing.T) {
	ctx, db := setup(t)
	for i, p := range []string{"shovel", "lamp", "carrot"} {
		id, err := Place(ctx, db, p)
		require.NoError(t, err)
		require.EqualValues(t, i+1, id)
	}
	var got []string
	down := errors.New("broker is down")
	err := Relay(ctx, db, func(e string) error {
		if len(got) == 1 {
			return down
		}
		got = append(got, e)
		return nil
	})
	assert.ErrorIs(t, err, down)
	assert.Equal(t, []string{"order 1 placed"}, got)

	ok := func(e string) error { got = append(got, e); return nil }
	require.NoError(t, Relay(ctx, db, ok))
	require.NoError(t, Relay(ctx, db, ok))
	assert.Equal(t, []string{"order 1 placed", "order 2 placed", "order 3 placed"}, got, "each event once, in order")
}

func TestBothOrNeither(t *testing.T) {
	ctx, db := setup(t)
	_, err := db.Exec(`DROP TABLE outbox`)
	require.NoError(t, err)
	_, err = Place(ctx, db, "shovel")
	assert.Error(t, err)
	assert.Zero(t, count(t, db, "orders"), "an order without its event was stored")
}

func TestCrashAfterPublish(t *testing.T) {
	ctx, db := setup(t)
	_, err := Place(ctx, db, "shovel")
	require.NoError(t, err)
	sent := 0
	assert.Panics(t, func() { Relay(ctx, db, func(string) error { sent++; panic("power cut") }) })
	require.NoError(t, Relay(ctx, db, func(string) error { sent++; return nil }))
	assert.Equal(t, 2, sent, "rather twice than never")
}
