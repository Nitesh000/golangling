// websocket1: WebSocket: talk both ways
//
// HTTP is question and answer. A WebSocket stays open and both sides can speak
// at any time: chats, games, live dashboards.
//
// YOUR TASK: write a handler that reads JSON messages until the client leaves.
//
//	{"type":"echo","text":"hi"}   answer {"type":"echo","text":"HI"}
//	{"type":"add","n":5}          answer {"type":"sum","n":<total so far>}
//	any other type                answer {"type":"error","text":"unknown type"}
//
// Every connection has its own total.
//
// Check it:  go run . check websocket1
// Stuck?     go run . hint websocket1

package websocket1

import (
	"net/http"

	"github.com/gorilla/websocket"
)

type Message struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	N    int    `json:"n,omitempty"`
}

var upgrader = websocket.Upgrader{}

func Handler(w http.ResponseWriter, r *http.Request) {
	// TODO
	_ = upgrader
}
