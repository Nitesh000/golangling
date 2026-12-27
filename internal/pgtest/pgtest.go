// Package pgtest gives each test an empty Postgres database of its own.
package pgtest

import (
	"context"
	"crypto/rand"
	"database/sql"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the driver "pgx"

	"github.com/Nitesh000/golangling/internal/db"
)

// Open returns a connection pool to an empty database. After the test,
// everything in it is deleted.
func Open(t testing.TB) *sql.DB {
	t.Helper()
	pool, err := sql.Open("pgx", URL(t))
	if err != nil {
		t.Fatal(err)
	}
	pool.SetMaxOpenConns(10)
	t.Cleanup(func() { pool.Close() })
	return pool
}

// URL returns the address of an empty database, like Open.
//
// It is really a new schema: a namespace inside one database, which is much
// faster to create.
func URL(t testing.TB) string {
	t.Helper()
	schema := "test_" + strings.ToLower(rand.Text())
	exec(t, "CREATE SCHEMA "+schema)
	t.Cleanup(func() { exec(t, "DROP SCHEMA "+schema+" CASCADE") })

	u, err := url.Parse(db.URL())
	if err != nil {
		t.Fatalf("GOLANGLING_DB is not a valid address: %v", err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	// Rather an error than a test that waits for ever.
	q.Set("lock_timeout", "5s")
	q.Set("statement_timeout", "10s")
	u.RawQuery = q.Encode()
	return u.String()
}

func exec(t testing.TB, query string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, db.URL())
	if err != nil {
		t.Fatalf("Can't reach Postgres. Start it with: go run . db start\n%v", err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, query); err != nil {
		t.Fatal(err)
	}
}
