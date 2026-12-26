package migrations

import (
	"context"
	"database/sql"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func TestMigrate(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	defer db.Close()

	files := fstest.MapFS{
		"002_age.sql":   file(`ALTER TABLE users ADD COLUMN age INTEGER`),
		"001_users.sql": file(`CREATE TABLE users (name TEXT); INSERT INTO users VALUES ('ada')`),
		"README.md":     file(`not a migration`),
	}
	got, err := Migrate(ctx, db, files)
	require.NoError(t, err)
	assert.Equal(t, []string{"001_users.sql", "002_age.sql"}, got)

	got, err = Migrate(ctx, db, files)
	require.NoError(t, err, "running it again must be fine")
	assert.Empty(t, got)

	files["003_city.sql"] = file(`ALTER TABLE users ADD COLUMN city TEXT`)
	files["004_bad.sql"] = file(`CREATE TABLE half (x TEXT); THIS IS NOT SQL`)
	files["005_never.sql"] = file(`CREATE TABLE never (x TEXT)`)
	got, err = Migrate(ctx, db, files)
	require.Error(t, err)
	assert.Equal(t, []string{"003_city.sql"}, got)

	tables := func(name string) (n int) {
		require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE name = ?`, name).Scan(&n))
		return
	}
	assert.Zero(t, tables("half"), "the failed migration left something behind")
	assert.Zero(t, tables("never"), "migrations after a failed one must not run")

	files["004_bad.sql"] = file(`CREATE TABLE half (x TEXT)`)
	got, err = Migrate(ctx, db, files)
	require.NoError(t, err)
	assert.Equal(t, []string{"004_bad.sql", "005_never.sql"}, got, "after fixing the file it should continue there")
}
