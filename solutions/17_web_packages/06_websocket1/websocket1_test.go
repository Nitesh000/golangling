package websocket1

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func dial(t *testing.T, srv *httptest.Server) func(Message) Message {
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	require.NoError(t, err, "couldn't open a WebSocket: does the handler upgrade the connection?")
	t.Cleanup(func() { conn.Close() })
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	return func(m Message) Message {
		t.Helper()
		require.NoError(t, conn.WriteJSON(m))
		var out Message
		require.NoError(t, conn.ReadJSON(&out))
		return out
	}
}

func TestHandler(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(Handler))
	defer srv.Close()
	a, b := dial(t, srv), dial(t, srv)
	assert.Equal(t, Message{Type: "echo", Text: "HI"}, a(Message{Type: "echo", Text: "hi"}))
	assert.Equal(t, Message{Type: "sum", N: 5}, a(Message{Type: "add", N: 5}))
	assert.Equal(t, Message{Type: "sum", N: 12}, a(Message{Type: "add", N: 7}))
	assert.Equal(t, Message{Type: "sum", N: 1}, b(Message{Type: "add", N: 1}), "connections must not share their total")
	assert.Equal(t, Message{Type: "error", Text: "unknown type"}, a(Message{Type: "dance"}))
}
