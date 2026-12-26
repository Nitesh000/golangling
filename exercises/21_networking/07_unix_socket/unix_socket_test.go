package unixsocket

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDaemon(t *testing.T) {
	dir, err := os.MkdirTemp("", "gl") // socket paths must be short
	require.NoError(t, err)
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "d.sock")
	require.NoError(t, os.WriteFile(path, nil, 0o644)) // left over from a crash

	ln, err := Listen(path)
	require.NoError(t, err)
	require.NotNil(t, ln)
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "containers of ", r.URL.Query().Get("user"))
	})}
	go srv.Serve(ln)
	defer srv.Close()

	assert.Equal(t, "unix", ln.Addr().Network())
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), "others must not be able to connect")
	}

	c := Client(path)
	defer c.CloseIdleConnections()
	resp, err := c.Get("http://daemon/containers?user=ada")
	require.NoError(t, err)
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "containers of ada", string(body))
}
