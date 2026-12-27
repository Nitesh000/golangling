// golang_migrate: golang-migrate: up, down, done
//
// You have built a migration tool yourself. At work you will probably meet
// golang-migrate. It can also go back, so each step has two files:
//
//	000001_users.up.sql      000001_users.down.sql
//
// Mind the order of a rollout: the old program still runs while the new one
// starts. So first add a column, then use it, and remove old ones much later.
//
// YOUR TASK: write Up and Undo, and complete the two files for step 2 in the
// folder migrations. It adds a column email of type TEXT to the table users.
//
// Check it:  go run . check golang_migrate
// Stuck?     go run . hint golang_migrate

package golangmigrate

import (
	"embed"

	_ "github.com/golang-migrate/migrate/v4"
)

//go:embed migrations
var files embed.FS

// Up brings the database to the newest version. If it is there already, that is
// not an error. url looks like "postgres://user:password@localhost/shop".
func Up(url string) error {
	// TODO
	return nil
}

// Undo takes back the last step.
func Undo(url string) error {
	// TODO
	return nil
}
