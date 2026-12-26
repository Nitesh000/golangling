// sql_injection: Bug hunt: the open back door
//
// Type  ' OR '1'='1  as the password and you are logged in as anybody. SQL
// injection has been known for decades and is still one of the most common
// security holes.
//
// YOUR TASK: close all three holes. Never build SQL out of user input!
//
// Check it:  go run . check sql_injection
// Stuck?     go run . hint sql_injection

package sqlinjection

import (
	"database/sql"
	"fmt"
)

// Login reports whether name and password match.
// (You know from the bcrypt exercise that real passwords must be hashed.)
func Login(db *sql.DB, name, password string) (bool, error) {
	var n int
	q := fmt.Sprintf("SELECT count(*) FROM users WHERE name = '%s' AND password = '%s'", name, password)
	err := db.QueryRow(q).Scan(&n)
	return n > 0, err
}

// Search returns the names containing term, sorted by the column sortBy: "name"
// or "age". Anything else means "name".
func Search(db *sql.DB, term, sortBy string) ([]string, error) {
	q := "SELECT name FROM users WHERE name LIKE '%" + term + "%' ORDER BY " + sortBy
	rows, err := db.Query(q)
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
