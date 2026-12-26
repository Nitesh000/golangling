package golangmigrate

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func setup(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "app.db"))
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	return db
}

func columns(t *testing.T, db *sql.DB) (names []string) {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM pragma_table_info('users') ORDER BY cid`)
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
	db := setup(t)
	require.NoError(t, Up(db))
	assert.Equal(t, []string{"id", "name", "email"}, columns(t, db))
	_, err := db.Exec(`INSERT INTO users (name, email) VALUES ('Ada', 'ada@example.com')`)
	require.NoError(t, err)

	require.NoError(t, Up(db), "every start of the program calls Up")

	require.NoError(t, Undo(db))
	assert.Equal(t, []string{"id", "name"}, columns(t, db))
	var name string
	require.NoError(t, db.QueryRow(`SELECT name FROM users`).Scan(&name), "undoing step 2 must keep the users")
	require.NoError(t, Up(db))
	assert.Equal(t, []string{"id", "name", "email"}, columns(t, db))
}
