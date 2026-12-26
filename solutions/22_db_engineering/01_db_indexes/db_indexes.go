// db_indexes: Read the query plan (one possible solution)

package dbindexes

// The table: orders(id INTEGER PRIMARY KEY, customer_id INTEGER, created TEXT,
// total INTEGER, note TEXT). created looks like "2026-03-02 14:30:00".

// Indexes is run once, after the table was created.
const Indexes = `
	CREATE INDEX orders_customer ON orders (customer_id, created);
	CREATE INDEX orders_created ON orders (created, total);
`

// LatestOrders returns the newest orders of one customer.
const LatestOrders = `SELECT id, note FROM orders WHERE customer_id = ?1 ORDER BY created DESC LIMIT 10`

// Revenue returns the sum of all orders of one day, like "2026-03-02". It must
// not touch the table at all, only an index.
const Revenue = `SELECT coalesce(sum(total), 0) FROM orders WHERE created >= ?1 AND created < date(?1, '+1 day')`
