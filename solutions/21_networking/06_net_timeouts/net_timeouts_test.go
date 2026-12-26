package nettimeouts

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const idle = 200 * time.Millisecond

func start(t *testing.T) (client net.Conn, done chan error) {
	t.Helper()
	client, server := net.Pipe()
	t.Cleanup(func() { client.Close() })
	done = make(chan error, 1)
	go func() { done <- Serve(server, idle) }()
	return client, done
}

func thrownOut(t *testing.T, done chan error, who string) {
	t.Helper()
	select {
	case err := <-done:
		assert.ErrorIs(t, err, os.ErrDeadlineExceeded)
	case <-time.After(10 * idle):
		t.Errorf("%s is still connected", who)
	}
}

func TestSilentClient(t *testing.T) {
	_, done := start(t)
	thrownOut(t, done, "a client that says nothing")
}

func TestClientThatDoesntRead(t *testing.T) {
	client, done := start(t)
	fmt.Fprintln(client, "hello")
	thrownOut(t, done, "a client that never reads its answer")
}

func TestBusyClientMayStay(t *testing.T) {
	client, done := start(t)
	r := bufio.NewReader(client)
	for range 6 { // longer than idle in total
		_, err := fmt.Fprintln(client, "hello")
		require.NoError(t, err, "a busy client was thrown out")
		line, err := r.ReadString('\n')
		require.NoError(t, err, "a busy client was thrown out")
		assert.Equal(t, "hello\n", line)
		time.Sleep(idle / 4)
	}
	client.Close()
	assert.NoError(t, <-done, "leaving is not an error")
}
