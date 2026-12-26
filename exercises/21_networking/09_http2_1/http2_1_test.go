package http2one

import (
	"io"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOneConnection(t *testing.T) {
	const n = 10
	var conns, inside atomic.Int32
	all := make(chan struct{})
	srv := NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/meet" {
			// Nobody gets an answer until all requests are here.
			if inside.Add(1) == n {
				close(all)
			}
			select {
			case <-all:
			case <-time.After(3 * time.Second):
				http.Error(w, "the others never came", 500)
				return
			}
		}
		io.WriteString(w, r.Proto)
	}))
	srv.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			conns.Add(1)
		}
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go srv.Serve(ln)
	defer srv.Close()
	base := "http://" + ln.Addr().String()

	c := NewClient()
	get := func(path string) string {
		resp, err := c.Get(base + path)
		if !assert.NoError(t, err) {
			return ""
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return string(body)
	}
	require.Equal(t, "HTTP/2.0", get("/"))
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() { assert.Equal(t, "HTTP/2.0", get("/meet")) })
	}
	wg.Wait()
	assert.EqualValues(t, 1, conns.Load(), "11 requests, 10 of them at the same time, should share one connection")

	resp, err := http.Get(base + "/")
	require.NoError(t, err, "old clients still use HTTP/1")
	defer resp.Body.Close()
	assert.Equal(t, 1, resp.ProtoMajor)
}
