// unix_socket: Talk to a daemon
//
// How does the docker command talk to its daemon? With ordinary HTTP, but over a
// Unix socket instead of a port. A socket file can't be reached from the
// network, and file permissions decide who may use it.
//
// YOUR TASK: write Listen and Client.
//
// Check it:  go run . check unix_socket
// Stuck?     go run . hint unix_socket

package unixsocket

import (
	"net"
	"net/http"
)

// Listen opens a socket at path that only the current user may use. A socket
// left over from a crash is replaced.
func Listen(path string) (net.Listener, error) {
	// TODO
	return nil, nil
}

// Client returns an HTTP client whose requests all go to the socket at path. The
// host in the URL doesn't matter.
func Client(path string) *http.Client {
	// TODO
	return http.DefaultClient
}
