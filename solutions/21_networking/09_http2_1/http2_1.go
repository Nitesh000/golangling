// http2_1: Many requests, one connection (one possible solution)

package http2one

import "net/http"

// NewServer returns a server that speaks HTTP/1 and also HTTP/2 without TLS.
func NewServer(h http.Handler) *http.Server {
	p := new(http.Protocols)
	p.SetHTTP1(true)
	p.SetUnencryptedHTTP2(true)
	return &http.Server{Handler: h, Protocols: p}
}

// NewClient returns a client that speaks only HTTP/2 without TLS.
func NewClient() *http.Client {
	p := new(http.Protocols)
	p.SetUnencryptedHTTP2(true)
	return &http.Client{Transport: &http.Transport{Protocols: p}}
}
