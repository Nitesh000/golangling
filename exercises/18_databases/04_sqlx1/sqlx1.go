// sqlx1: sqlx: less typing
//
// sqlx is a thin layer on database/sql that takes over the tedious scanning.
//
// YOUR TASK: add the tags and write the functions. The table is
//
//	products(id BIGINT GENERATED ALWAYS AS IDENTITY, name TEXT, unit_price INTEGER)
//
// Check it:  go run . check sqlx1
// Stuck?     go run . hint sqlx1

package sqlx1

import "github.com/jmoiron/sqlx"

type Product struct {
	ID        int
	Name      string
	UnitPrice int
}

// Insert stores all products at once. The database chooses the ids.
func Insert(db *sqlx.DB, products []Product) error {
	// TODO
	return nil
}

// Cheaper returns the products below max, cheapest first.
func Cheaper(db *sqlx.DB, max int) ([]Product, error) {
	// TODO
	return nil, nil
}

// ByIDs returns the products with these ids, ordered by id.
func ByIDs(db *sqlx.DB, ids []int) ([]Product, error) {
	// TODO
	return nil, nil
}
