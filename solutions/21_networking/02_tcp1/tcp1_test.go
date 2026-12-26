package tcp1

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func dial(t *testing.T, ln net.Listener) (ask func(string) string) {
	t.Helper()
	conn, err := net.Dial("tcp", ln.Addr().String())
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(3 * time.Second))
	r := bufio.NewReader(conn)
	return func(s string) string {
		t.Helper()
		fmt.Fprintln(conn, s)
		line, err := r.ReadString('\n')
		require.NoError(t, err, "no answer to %q", s)
		return strings.TrimSuffix(line, "\n")
	}
}

func TestServe(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() { done <- Serve(ln, strings.ToUpper) }()
	defer ln.Close()

	ada, bob := dial(t, ln), dial(t, ln)
	assert.Equal(t, "I AM BOB", bob("I am Bob"), "the second client must not wait for the first")
	assert.Equal(t, "HELLO", ada("hello"))
	assert.Equal(t, "AGAIN", ada("again"), "a connection stays open for more lines")

	ln.Close()
	select {
	case err := <-done:
		assert.NoError(t, err, "closing the listener is a normal end")
	case <-time.After(3 * time.Second):
		t.Fatal("Serve doesn't return after the listener was closed")
	}
}
