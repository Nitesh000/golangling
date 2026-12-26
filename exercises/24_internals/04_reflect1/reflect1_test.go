package reflect1

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type config struct {
	Host    string        `env:"HOST" default:"localhost"`
	Port    int           `env:"PORT" default:"8080"`
	Debug   bool          `env:"DEBUG"`
	Timeout time.Duration `env:"TIMEOUT"`
	Name    string
}

func env(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func TestLoad(t *testing.T) {
	c := config{Name: "shop", Timeout: time.Minute}
	require.NoError(t, Load(&c, env(map[string]string{"PORT": "9000", "DEBUG": "true", "HOST": "", "Name": "x"})))
	assert.Equal(t, config{Host: "", Port: 9000, Debug: true, Timeout: time.Minute, Name: "shop"}, c,
		"HOST is set to nothing on purpose, and TIMEOUT isn't set at all")
	c = config{}
	require.NoError(t, Load(&c, env(map[string]string{"TIMEOUT": "1m30s"})))
	assert.Equal(t, config{Host: "localhost", Port: 8080, Timeout: 90 * time.Second}, c)
}

func TestErrors(t *testing.T) {
	assert.ErrorContains(t, Load(&config{}, env(map[string]string{"PORT": "many"})), "PORT")
	assert.ErrorContains(t, Load(&config{}, env(map[string]string{"TIMEOUT": "soon"})), "TIMEOUT")
	assert.ErrorContains(t, Load(&struct {
		X []int `env:"LIST"`
	}{}, env(map[string]string{"LIST": "1"})), "LIST")
	assert.ErrorContains(t, Load(&struct {
		secret string `env:"SECRET"`
	}{}, env(map[string]string{"SECRET": "1"})), "SECRET", "a field that isn't exported can't be set")
}

func TestTarget(t *testing.T) {
	n := 1
	for _, bad := range []any{config{}, &n, nil, "text"} {
		assert.ErrorIs(t, Load(bad, env(nil)), ErrTarget, "%T", bad)
	}
}
