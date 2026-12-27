// sql_injection: Bug hunt: the open back door (one possible solution)

package sqlinjection

import (
	"database/sql"
)

// Login reports whether name and password match.
// (You know from the bcrypt exercise that real passwords must be hashed.)
func Login(db *sql.DB, name, password string) (bool, error) {
	var n int
	err := db.QueryRow(`SELECT count(*) FROM users WHERE name = $1 AND password = $2`, name, password).Scan(&n)
	return n > 0, err
}

// Search returns the names containing term, sorted by the column sortBy: "name"
// or "age". Anything else means "name".
func Search(db *sql.DB, term, sortBy string) ([]string, error) {
	order := "name"
	if sortBy == "age" {
		order = "age"
	}
	// order is one of our own two constants, never the user's text.
	rows, err := db.Query(`SELECT name FROM users WHERE name LIKE $1 ORDER BY `+order, "%"+term+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
