package sql1

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite" // registers the driver "sqlite"
)

func newStore(t *testing.T) *Store {
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	db.SetMaxOpenConns(1) // each connection would get its own memory database
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec(`CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT NOT NULL, year INTEGER NOT NULL)`)
	require.NoError(t, err)
	return &Store{db}
}

func TestAddAndGet(t *testing.T) {
	s := newStore(t)
	id, err := s.Add(t.Context(), "Robert'); DROP TABLE books;--", 2015)
	require.NoError(t, err)
	b, err := s.Get(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, Book{1, "Robert'); DROP TABLE books;--", 2015}, b)
	_, err = s.Get(t.Context(), 99)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestSince(t *testing.T) {
	s := newStore(t)
	for _, b := range []Book{{0, "C", 2020}, {0, "A", 1999}, {0, "B", 2012}} {
		_, err := s.Add(t.Context(), b.Title, b.Year)
		require.NoError(t, err)
	}
	got, err := s.Since(t.Context(), 2000)
	require.NoError(t, err)
	assert.Equal(t, []Book{{3, "B", 2012}, {1, "C", 2020}}, got)
	// With one connection, forgetting rows.Close would block here forever.
	_, err = s.Add(t.Context(), "D", 2021)
	assert.NoError(t, err)
}

func TestRename(t *testing.T) {
	s := newStore(t)
	id, _ := s.Add(t.Context(), "Old", 2000)
	require.NoError(t, s.Rename(t.Context(), id, "New"))
	b, _ := s.Get(t.Context(), id)
	assert.Equal(t, "New", b.Title)
	assert.ErrorIs(t, s.Rename(t.Context(), 99, "X"), ErrNotFound)
}
