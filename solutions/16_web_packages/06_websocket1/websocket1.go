// websocket1: WebSocket: talk both ways (one possible solution)

package websocket1

import (
	"net/http"
	"strings"

	"github.com/gorilla/websocket"
)

type Message struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	N    int    `json:"n,omitempty"`
}

var upgrader = websocket.Upgrader{}

func Handler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // Upgrade has already answered
	}
	defer conn.Close()
	conn.SetReadLimit(64 << 10) // nobody gets to fill our memory

	total := 0
	for {
		var in Message
		if err := conn.ReadJSON(&in); err != nil {
			return
		}
		var out Message
		switch in.Type {
		case "echo":
			out = Message{Type: "echo", Text: strings.ToUpper(in.Text)}
		case "add":
			total += in.N
			out = Message{Type: "sum", N: total}
		default:
			out = Message{Type: "error", Text: "unknown type"}
		}
		if err := conn.WriteJSON(out); err != nil {
			return
		}
	}
}
