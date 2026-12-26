// db_indexes: Read the query plan
//
// Without an index the database reads every row. You don't notice with 100
// rows, but you do with 100 million. Ask it what it is going to do:
//
//	EXPLAIN QUERY PLAN SELECT ...        (Postgres: EXPLAIN ANALYZE SELECT ...)
//
// Each index makes reading faster, and writing slower. So add only those that a
// query needs.
//
// YOUR TASK: no query may SCAN the table or sort in a temporary B-tree. Create at
// most two indexes. One query has to be rewritten as well.
//
// Check it:  go run . check db_indexes
// Stuck?     go run . hint db_indexes

package dbindexes

// The table: orders(id INTEGER PRIMARY KEY, customer_id INTEGER, created TEXT,
// total INTEGER, note TEXT). created looks like "2026-03-02 14:30:00".

// Indexes is run once, after the table was created.
const Indexes = `
	-- TODO: CREATE INDEX name ON orders (columns...);
`

// LatestOrders returns the newest orders of one customer.
const LatestOrders = `SELECT id, note FROM orders WHERE customer_id = ?1 ORDER BY created DESC LIMIT 10`

// Revenue returns the sum of all orders of one day, like "2026-03-02". It must
// not touch the table at all, only an index.
const Revenue = `SELECT coalesce(sum(total), 0) FROM orders WHERE date(created) = ?1`
