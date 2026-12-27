package sqlx1

import (
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Nitesh000/golangling/internal/pgtest"
)

func TestProducts(t *testing.T) {
	db := sqlx.NewDb(pgtest.Open(t), "pgx")
	db.MustExec(`CREATE TABLE products (id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, name TEXT, unit_price INTEGER)`)

	require.NoError(t, Insert(db, []Product{{Name: "tea", UnitPrice: 300}, {Name: "cake", UnitPrice: 450}, {Name: "water", UnitPrice: 100}}))
	got, err := Cheaper(db, 400)
	require.NoError(t, err)
	assert.Equal(t, []Product{{3, "water", 100}, {1, "tea", 300}}, got)
	got, err = ByIDs(db, []int{3, 2, 99})
	require.NoError(t, err)
	assert.Equal(t, []Product{{2, "cake", 450}, {3, "water", 100}}, got)
	got, err = ByIDs(db, nil)
	require.NoError(t, err, "an empty list is no error")
	assert.Empty(t, got)
}
