package viper1

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaults(t *testing.T) {
	c, err := Load(strings.NewReader(""))
	require.NoError(t, err)
	assert.Equal(t, 8080, c.Port)
	assert.Equal(t, "localhost", c.DB.Host)
	assert.Equal(t, "app", c.DB.Name)
}

func TestPrecedence(t *testing.T) {
	t.Setenv("APP_DB_HOST", "db.prod")
	t.Setenv("APP_PORT", "7000")
	c, err := Load(strings.NewReader("port: 9000\ndb:\n  host: db.dev\n  name: shop\n"))
	require.NoError(t, err)
	assert.Equal(t, 7000, c.Port, "the environment beats the file")
	assert.Equal(t, "db.prod", c.DB.Host, "the environment beats the file, for nested keys too")
	assert.Equal(t, "shop", c.DB.Name, "the file beats the default")
}

func TestBadFile(t *testing.T) {
	_, err := Load(strings.NewReader("port: [oops"))
	assert.Error(t, err)
	_, err = Load(strings.NewReader("port: many"))
	assert.Error(t, err)
}
