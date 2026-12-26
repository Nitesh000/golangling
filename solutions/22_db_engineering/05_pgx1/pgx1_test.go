package pgx1

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mock(t *testing.T) pgxmock.PgxPoolIface {
	t.Helper()
	m, err := pgxmock.NewPool()
	require.NoError(t, err)
	t.Cleanup(m.Close)
	return m
}

func TestFind(t *testing.T) {
	m := mock(t)
	m.ExpectQuery(`(?is)SELECT .+ FROM users WHERE name = \$1 ORDER BY id`).WithArgs("Ada").
		WillReturnRows(pgxmock.NewRows([]string{"id", "name", "email"}).AddRow(int64(1), "Ada", "a@x.io").AddRow(int64(7), "Ada", "ada@y.io"))
	got, err := Find(t.Context(), m, "Ada")
	require.NoError(t, err)
	assert.Equal(t, []User{{1, "Ada", "a@x.io"}, {7, "Ada", "ada@y.io"}}, got)
	assert.NoError(t, m.ExpectationsWereMet())
}

func TestFindFails(t *testing.T) {
	m := mock(t)
	broken := errors.New("connection lost")
	m.ExpectQuery(`SELECT`).WithArgs("Ada").WillReturnError(broken)
	_, err := Find(t.Context(), m, "Ada")
	assert.ErrorIs(t, err, broken)
}

func TestAdd(t *testing.T) {
	m := mock(t)
	m.ExpectQuery(`(?is)INSERT INTO users .+ VALUES \(\$1, \$2\) RETURNING id`).WithArgs("Ada", "a@x.io").
		WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(int64(42)))
	id, err := Add(t.Context(), m, "Ada", "a@x.io")
	require.NoError(t, err)
	assert.EqualValues(t, 42, id)
}

func TestAddErrors(t *testing.T) {
	m := mock(t)
	m.ExpectQuery(`INSERT`).WithArgs("Ada", "a@x.io").WillReturnError(&pgconn.PgError{Code: "23505"})
	_, err := Add(t.Context(), m, "Ada", "a@x.io")
	assert.ErrorIs(t, err, ErrEmailTaken)
	m.ExpectQuery(`INSERT`).WithArgs("Ada", "a@x.io").WillReturnError(&pgconn.PgError{Code: "53300"})
	_, err = Add(t.Context(), m, "Ada", "a@x.io")
	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrEmailTaken, "too many connections has nothing to do with the email")
}
