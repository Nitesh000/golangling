package sqlinjection

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func open(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec(`CREATE TABLE users (name TEXT, age INTEGER, password TEXT);
		INSERT INTO users VALUES ('ada', 36, 'pw1'), ('bob', 20, 'pw2'), ('barb', 50, 'pw3')`)
	require.NoError(t, err)
	return db
}

func TestLogin(t *testing.T) {
	db := open(t)
	ok, err := Login(db, "ada", "pw1")
	assert.True(t, ok)
	assert.NoError(t, err)
	for _, pw := range []string{"wrong", "' OR '1'='1", "' OR 1=1 --"} {
		ok, err := Login(db, "ada", pw)
		assert.False(t, ok, "logged in with the password %q", pw)
		assert.NoError(t, err)
	}
}

func TestSearch(t *testing.T) {
	db := open(t)
	got, err := Search(db, "b", "age")
	require.NoError(t, err)
	assert.Equal(t, []string{"bob", "barb"}, got)
	got, _ = Search(db, "b", "name")
	assert.Equal(t, []string{"barb", "bob"}, got)
	got, err = Search(db, "x' UNION SELECT password FROM users --", "name")
	assert.NoError(t, err)
	assert.Empty(t, got, "the search leaked passwords")
	got, err = Search(db, "b", "(CASE WHEN (SELECT password FROM users LIMIT 1) = 'pw1' THEN age ELSE name END)")
	assert.NoError(t, err)
	assert.Equal(t, []string{"barb", "bob"}, got, "the sort order can be abused to read data")
}
