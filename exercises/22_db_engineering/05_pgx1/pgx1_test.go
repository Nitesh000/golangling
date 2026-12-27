package pgx1

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Nitesh000/golangling/internal/pgtest"
)

func setup(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), pgtest.URL(t))
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	_, err = pool.Exec(t.Context(), `CREATE TABLE users (id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, name VARCHAR(20) NOT NULL, email TEXT UNIQUE NOT NULL)`)
	require.NoError(t, err)
	return pool
}

func TestAddAndFind(t *testing.T) {
	db := setup(t)
	for i, u := range []User{{0, "Ada", "a@x.io"}, {0, "Bob", "b@x.io"}, {0, "Ada", "ada@y.io"}} {
		id, err := Add(t.Context(), db, u.Name, u.Email)
		require.NoError(t, err)
		assert.EqualValues(t, i+1, id)
	}
	got, err := Find(t.Context(), db, "Ada")
	require.NoError(t, err)
	assert.Equal(t, []User{{1, "Ada", "a@x.io"}, {3, "Ada", "ada@y.io"}}, got)
	got, err = Find(t.Context(), db, "' OR 1=1 --")
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestAddErrors(t *testing.T) {
	db := setup(t)
	_, err := Add(t.Context(), db, "Ada", "a@x.io")
	require.NoError(t, err)
	_, err = Add(t.Context(), db, "Eve", "a@x.io")
	assert.ErrorIs(t, err, ErrEmailTaken)
	_, err = Add(t.Context(), db, "a name that is much too long", "c@x.io")
	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrEmailTaken, "the name was too long, which has nothing to do with the email")
}

func TestDatabaseGone(t *testing.T) {
	db := setup(t)
	db.Close()
	_, err := Find(t.Context(), db, "Ada")
	assert.Error(t, err)
	_, err = Add(t.Context(), db, "Ada", "a@x.io")
	assert.Error(t, err)
}
