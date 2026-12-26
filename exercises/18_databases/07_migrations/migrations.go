// migrations: Checkpoint: evolving a schema
//
// Checkpoint! Databases change along with the code. Migration tools such as
// golang-migrate and goose apply numbered SQL files exactly once, in order.
// Real programs ship the files inside the binary with go:embed, which gives
// them an fs.FS, just like the tests here do.
//
// YOUR TASK: write Migrate. It applies all *.sql files that haven't been
// applied yet, in order of their names, remembers them in the table
// schema_migrations(name), and returns the names it applied now. If a file
// fails, it is rolled back completely; the ones before it stay.
//
// Check it:  go run . check migrations
// Stuck?     go run . hint migrations

package migrations

import (
	"context"
	"database/sql"
	"io/fs"
)

func Migrate(ctx context.Context, db *sql.DB, files fs.FS) (applied []string, err error) {
	// TODO
	return nil, nil
}
