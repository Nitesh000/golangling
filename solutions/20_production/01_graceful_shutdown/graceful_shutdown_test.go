package shutdown

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func run(t *testing.T, work, grace time.Duration) (body string, reqErr, serveErr error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { l.Close() })
	started := make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		time.Sleep(work)
		io.WriteString(w, "finished")
	})
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, l, h, grace) }()
	asked := make(chan struct{})
	go func() {
		defer close(asked)
		client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 3 * time.Second}
		var resp *http.Response
		if resp, reqErr = client.Get("http://" + l.Addr().String()); reqErr == nil {
			defer resp.Body.Close()
			data, _ := io.ReadAll(resp.Body)
			body = string(data)
		}
	}()
	<-started
	stop() // the signal arrives while the request is running
	select {
	case serveErr = <-served:
	case <-time.After(3 * time.Second):
		t.Fatal("Serve didn't return after its context ended")
	}
	<-asked
	return body, reqErr, serveErr
}

func TestFinishesRunningRequests(t *testing.T) {
	body, reqErr, err := run(t, 200*time.Millisecond, 2*time.Second)
	assert.NoError(t, reqErr, "the running request was cut off")
	assert.Equal(t, "finished", body)
	assert.NoError(t, err)
}

func TestGivesUpAfterGrace(t *testing.T) {
	start := time.Now()
	_, _, err := run(t, time.Second, 50*time.Millisecond)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Less(t, time.Since(start), 2*time.Second)
}

func TestServerFailure(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	l.Close()
	assert.Error(t, Serve(t.Context(), l, nil, time.Second), "serving on a closed listener should fail at once")
}
