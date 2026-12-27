// sqlx1: sqlx: less typing (one possible solution)

package sqlx1

import "github.com/jmoiron/sqlx"

type Product struct {
	ID        int    `db:"id"`
	Name      string `db:"name"`
	UnitPrice int    `db:"unit_price"`
}

// Insert stores all products at once. The database chooses the ids.
func Insert(db *sqlx.DB, products []Product) error {
	_, err := db.NamedExec(`INSERT INTO products (name, unit_price) VALUES (:name, :unit_price)`, products)
	return err
}

// Cheaper returns the products below max, cheapest first.
func Cheaper(db *sqlx.DB, max int) ([]Product, error) {
	var out []Product
	err := db.Select(&out, `SELECT id, name, unit_price FROM products WHERE unit_price < $1 ORDER BY unit_price`, max)
	return out, err
}

// ByIDs returns the products with these ids, ordered by id.
func ByIDs(db *sqlx.DB, ids []int) ([]Product, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query, args, err := sqlx.In(`SELECT id, name, unit_price FROM products WHERE id IN (?) ORDER BY id`, ids)
	if err != nil {
		return nil, err
	}
	var out []Product
	err = db.Select(&out, db.Rebind(query), args...)
	return out, err
}
