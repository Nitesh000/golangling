package dbindexes

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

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
	_, err = db.Exec(`CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, created TEXT, total INTEGER, note TEXT)`)
	require.NoError(t, err)
	_, err = db.Exec(Indexes)
	require.NoError(t, err)
	for i := range 60 {
		_, err := db.Exec(`INSERT INTO orders (customer_id, created, total, note) VALUES (?, ?, ?, ?)`,
			i%3, fmt.Sprintf("2026-03-%02d %02d:59:59", 1+i/20, i%24), i, fmt.Sprint("n", i))
		require.NoError(t, err)
	}
	return db
}

func plan(t *testing.T, db *sql.DB, query string, arg any) string {
	t.Helper()
	rows, err := db.Query("EXPLAIN QUERY PLAN "+query, arg)
	require.NoError(t, err)
	defer rows.Close()
	var out []string
	for rows.Next() {
		var a, b, c int
		var detail string
		require.NoError(t, rows.Scan(&a, &b, &c, &detail))
		out = append(out, detail)
	}
	require.NoError(t, rows.Err())
	return strings.Join(out, "\n")
}

func TestLatestOrdersPlan(t *testing.T) {
	p := plan(t, setup(t), LatestOrders, 1)
	assert.NotContains(t, p, "SCAN", "the whole table is read")
	assert.NotContains(t, p, "TEMP B-TREE", "the rows are found, but have to be sorted")
}

func TestRevenuePlan(t *testing.T) {
	p := plan(t, setup(t), Revenue, "2026-03-02")
	assert.NotContains(t, p, "SCAN", "every row is read")
	assert.Contains(t, p, "COVERING INDEX", "the table itself is visited too")
}

func TestStillCorrect(t *testing.T) {
	db := setup(t)
	var sum int
	require.NoError(t, db.QueryRow(Revenue, "2026-03-02").Scan(&sum))
	assert.Equal(t, 590, sum, "orders 20 to 39")
	require.NoError(t, db.QueryRow(Revenue, "1999-01-01").Scan(&sum))
	assert.Equal(t, 0, sum)
}

func TestNotTooMany(t *testing.T) {
	var n int
	require.NoError(t, setup(t).QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'index'`).Scan(&n))
	assert.LessOrEqual(t, n, 2, "each index slows down writing")
}
