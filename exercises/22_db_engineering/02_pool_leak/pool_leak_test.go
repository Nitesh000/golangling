package poolleak

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func setup(t *testing.T) (context.Context, *sql.DB) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`
		CREATE TABLE authors (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT, author_id INTEGER);
		INSERT INTO authors VALUES (1, 'Herbert'), (2, 'Le Guin');
		INSERT INTO books VALUES (1, 'Dune', 1), (2, 'The Dispossessed', 2), (3, 'Children of Dune', 1);`)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	t.Cleanup(cancel)
	return ctx, db
}

func TestFirstLong(t *testing.T) {
	ctx, db := setup(t)
	for range 3 {
		got, err := FirstLong(ctx, db, 10)
		require.NoError(t, err, "the pool is empty, somebody didn't give the connection back")
		assert.Equal(t, "The Dispossessed", got)
		require.Zero(t, db.Stats().InUse, "FirstLong is done, but its connection is still in use")
	}
}

func TestCatalog(t *testing.T) {
	ctx, db := setup(t)
	got, err := Catalog(ctx, db)
	require.NoError(t, err, "Catalog waits for a second connection while it holds the first")
	assert.Equal(t, []string{"Dune by Herbert", "The Dispossessed by Le Guin", "Children of Dune by Herbert"}, got)
}
