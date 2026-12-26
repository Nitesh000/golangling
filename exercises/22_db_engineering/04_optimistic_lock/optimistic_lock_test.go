package optimisticlock

import (
	"context"
	"database/sql"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func setup(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec(`CREATE TABLE pages (id INTEGER PRIMARY KEY, text TEXT, version INTEGER); INSERT INTO pages VALUES (1, 'start', 1)`)
	require.NoError(t, err)
	return db
}

func TestConflict(t *testing.T) {
	db := setup(t)
	ada, err := Load(t.Context(), db, 1)
	require.NoError(t, err)
	bob := ada
	ada.Text, bob.Text = "by Ada", "by Bob"
	require.NoError(t, Save(t.Context(), db, ada))
	assert.ErrorIs(t, Save(t.Context(), db, bob), ErrConflict)
	p, _ := Load(t.Context(), db, 1)
	assert.Equal(t, Page{1, "by Ada", 2}, p, "Bob must not overwrite Ada's work")
}

func TestEditTogether(t *testing.T) {
	db := setup(t)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			assert.NoError(t, Edit(t.Context(), db, 1, func(s string) string { time.Sleep(100 * time.Microsecond); return s + "+" }))
		})
	}
	wg.Wait()
	p, _ := Load(t.Context(), db, 1)
	assert.Equal(t, 20, strings.Count(p.Text, "+"), "20 people edited, all changes must be there")
	assert.Equal(t, 21, p.Version)
}

func TestEditGivesUp(t *testing.T) {
	db := setup(t)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	// Somebody is always faster.
	err := Edit(ctx, db, 1, func(s string) string {
		db.Exec(`UPDATE pages SET version = version + 1`)
		return s
	})
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.ErrorIs(t, Edit(t.Context(), db, 99, strings.ToUpper), sql.ErrNoRows)
}
