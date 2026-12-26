package gorm1

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func open(t *testing.T) (*gorm.DB, *int) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	require.NoError(t, err)
	raw, _ := db.DB()
	raw.SetMaxOpenConns(1)
	t.Cleanup(func() { raw.Close() })
	require.NoError(t, db.AutoMigrate(&User{}, &Post{}))
	queries := 0
	count := func(*gorm.DB) { queries++ }
	db.Callback().Query().After("gorm:query").Register("count", count)
	db.Callback().Row().After("gorm:row").Register("count", count)
	return db, &queries
}

func TestBlog(t *testing.T) {
	db, queries := open(t)
	require.NoError(t, AddUser(db, "ada", "Go tips", "Go traps"))
	require.NoError(t, AddUser(db, "bob", "Hello"))
	require.NoError(t, AddUser(db, "cleo"))
	assert.Error(t, AddUser(db, "ada"), "names are unique")

	require.NoError(t, Publish(db, "Go tips"))
	require.NoError(t, Publish(db, "Hello"))
	assert.ErrorIs(t, Publish(db, "Missing"), gorm.ErrRecordNotFound)

	*queries = 0
	got, err := Overview(db)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"ada": 1, "bob": 1, "cleo": 0}, got)
	assert.LessOrEqual(t, *queries, 2, "Overview sent too many queries: is there one per user?")
}
