// unix_socket: Talk to a daemon (one possible solution)

package unixsocket

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"os"
)

// Listen opens a socket at path that only the current user may use. A socket
// left over from a crash is replaced.
func Listen(path string) (net.Listener, error) {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		ln.Close()
		return nil, err
	}
	return ln, nil
}

// Client returns an HTTP client whose requests all go to the socket at path. The
// host in the URL doesn't matter.
func Client(path string) *http.Client {
	return &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", path)
		},
	}}
}
