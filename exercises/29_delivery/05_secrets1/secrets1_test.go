package secrets1

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type config struct {
	User     string
	Password Secret
}

func TestNeverPrinted(t *testing.T) {
	c := config{"ada", New("carrot123")}
	js, err := json.Marshal(c)
	require.NoError(t, err)
	var log bytes.Buffer
	slog.New(slog.NewTextHandler(&log, nil)).Info("start", "password", c.Password)
	slog.New(slog.NewJSONHandler(&log, nil)).Info("start", "password", c.Password)
	for name, out := range map[string]string{
		"%v": fmt.Sprintf("%v", c), "%+v": fmt.Sprintf("%+v", c), "%#v": fmt.Sprintf("%#v", c), "%s": fmt.Sprintf("%s", c.Password),
		"%q": fmt.Sprintf("%q", c.Password), "json": string(js), "slog": log.String(),
		"an error": errors.New(fmt.Sprint("login failed: ", c.Password)).Error(),
	} {
		assert.NotContains(t, out, "carrot123", "%s reveals the password", name)
		assert.Contains(t, out, "[secret]", name)
	}
	assert.Equal(t, "carrot123", c.Password.Reveal())
}

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestLoad(t *testing.T) {
	file := filepath.Join(t.TempDir(), "db")
	require.NoError(t, os.WriteFile(file, []byte(" from file \n"), 0o600))

	s, err := Load("DB", env(map[string]string{"DB": "from env"}))
	require.NoError(t, err)
	assert.Equal(t, "from env", s.Reveal())
	s, err = Load("DB", env(map[string]string{"DB": "from env", "DB_FILE": file}))
	require.NoError(t, err)
	assert.Equal(t, " from file ", s.Reveal(), "only the line break is cut off. Spaces can belong to a password")
}

func TestLoadErrors(t *testing.T) {
	_, err := Load("DB", env(nil))
	assert.ErrorContains(t, err, "DB")
	_, err = Load("DB", env(map[string]string{"DB": "x", "DB_FILE": filepath.Join(t.TempDir(), "nope")}))
	assert.ErrorIs(t, err, fs.ErrNotExist, "don't silently use something else than what was asked for")
}
