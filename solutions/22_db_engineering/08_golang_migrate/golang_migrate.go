// golang_migrate: golang-migrate: up, down, done (one possible solution)

package golangmigrate

import (
	"embed"
	"errors"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // for pgx5://
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations
var files embed.FS

// Up brings the database to the newest version. If it is there already, that is
// not an error. url looks like "postgres://user:password@localhost/shop".
func Up(url string) error {
	m, err := open(url)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}

// Undo takes back the last step.
func Undo(url string) error {
	m, err := open(url)
	if err != nil {
		return err
	}
	defer m.Close()
	return m.Steps(-1)
}

func open(url string) (*migrate.Migrate, error) {
	src, err := iofs.New(files, "migrations")
	if err != nil {
		return nil, err
	}
	return migrate.NewWithSourceInstance("iofs", src, "pgx5"+strings.TrimPrefix(url, "postgres"))
}
