// http2_1: Many requests, one connection
//
// With HTTP/1.1 a connection carries one request at a time, so browsers open
// six of them. HTTP/2 mixes many requests on one connection. Go uses it by
// itself for https://. Inside a data centre people often use HTTP/2 without
// TLS (called h2c), for example for gRPC, and that must be turned on.
//
// YOUR TASK: configure the server and the client.
//
// Check it:  go run . check http2_1
// Stuck?     go run . hint http2_1

package http2one

import "net/http"

// NewServer returns a server that speaks HTTP/1 and also HTTP/2 without TLS.
func NewServer(h http.Handler) *http.Server {
	// TODO
	return &http.Server{Handler: h}
}

// NewClient returns a client that speaks only HTTP/2 without TLS.
func NewClient() *http.Client {
	// TODO
	return &http.Client{}
}
