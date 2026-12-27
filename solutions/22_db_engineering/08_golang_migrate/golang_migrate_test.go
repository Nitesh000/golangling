package golangmigrate

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Nitesh000/golangling/internal/pgtest"
)

func setup(t *testing.T) (url string, db *sql.DB) {
	t.Helper()
	url = pgtest.URL(t)
	db, err := sql.Open("pgx", url)
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	return url, db
}

func columns(t *testing.T, db *sql.DB) (names []string) {
	t.Helper()
	rows, err := db.Query(`SELECT column_name FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'users' ORDER BY ordinal_position`)
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var n string
		require.NoError(t, rows.Scan(&n))
		names = append(names, n)
	}
	return names
}

func TestUpAndUndo(t *testing.T) {
	url, db := setup(t)
	require.NoError(t, Up(url))
	assert.Equal(t, []string{"id", "name", "email"}, columns(t, db))
	_, err := db.Exec(`INSERT INTO users (name, email) VALUES ('Ada', 'ada@example.com')`)
	require.NoError(t, err)

	require.NoError(t, Up(url), "every start of the program calls Up")

	require.NoError(t, Undo(url))
	assert.Equal(t, []string{"id", "name"}, columns(t, db))
	var name string
	require.NoError(t, db.QueryRow(`SELECT name FROM users`).Scan(&name), "undoing step 2 must keep the users")
	require.NoError(t, Up(url))
	assert.Equal(t, []string{"id", "name", "email"}, columns(t, db))
}
