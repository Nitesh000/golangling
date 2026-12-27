package dbindexes

import (
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Nitesh000/golangling/internal/pgtest"
)

// setup stores 1000 orders a day for 20 days, one every 80 seconds.
func setup(t *testing.T) *sql.DB {
	t.Helper()
	db := pgtest.Open(t)
	_, err := db.Exec(`CREATE TABLE orders (id BIGINT PRIMARY KEY, customer_id INTEGER, created TIMESTAMP, total INTEGER, note TEXT)`)
	require.NoError(t, err)
	_, err = db.Exec(Indexes)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO orders SELECT i, i % 500, TIMESTAMP '2026-03-01' + (i % 1000) * INTERVAL '80 seconds' + (i / 1000) * INTERVAL '1 day',
		i / 1000, 'note ' || i FROM generate_series(0, 19999) AS i`)
	require.NoError(t, err)
	// The planner needs up-to-date statistics. For an Index Only Scan all rows must
	// also be marked as visible, which has to wait for transactions of other tests.
	require.Eventually(t, func() bool {
		var ready bool
		_, err := db.Exec(`VACUUM ANALYZE orders`)
		return err == nil && db.QueryRow(`SELECT relallvisible = relpages FROM pg_class WHERE oid = 'orders'::regclass`).Scan(&ready) == nil && ready
	}, 8*time.Second, 20*time.Millisecond)
	return db
}

func plan(t *testing.T, db *sql.DB, query string, arg any) string {
	t.Helper()
	rows, err := db.Query("EXPLAIN "+query, arg)
	require.NoError(t, err)
	defer rows.Close()
	var out []string
	for rows.Next() {
		var line string
		require.NoError(t, rows.Scan(&line))
		out = append(out, line)
	}
	require.NoError(t, rows.Err())
	return strings.Join(out, "\n")
}

func TestLatestOrdersPlan(t *testing.T) {
	p := plan(t, setup(t), LatestOrders, 1)
	assert.NotContains(t, p, "Seq Scan", "the whole table is read")
	assert.NotContains(t, p, "Sort", "the rows are found, but have to be sorted")
}

func TestRevenuePlan(t *testing.T) {
	p := plan(t, setup(t), Revenue, "2026-03-02")
	assert.NotContains(t, p, "Seq Scan", "every row is read")
	assert.Contains(t, p, "Index Only Scan", "the table itself is visited too")
}

func TestStillCorrect(t *testing.T) {
	db := setup(t)
	var sum int
	require.NoError(t, db.QueryRow(Revenue, "2026-03-05").Scan(&sum))
	assert.Equal(t, 4000, sum, "1000 orders of 4 each")
	require.NoError(t, db.QueryRow(Revenue, "1999-01-01").Scan(&sum))
	assert.Equal(t, 0, sum)
}

func TestNotTooMany(t *testing.T) {
	var n int
	require.NoError(t, setup(t).QueryRow(`SELECT count(*) FROM pg_indexes WHERE schemaname = current_schema()`).Scan(&n))
	assert.LessOrEqual(t, n, 1+2, "each index slows down writing (one belongs to the primary key)")
}
