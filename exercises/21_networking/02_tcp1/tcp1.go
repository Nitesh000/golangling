// tcp1: Your first TCP server
//
// Below every web server there is this: a listener that accepts connections,
// and a goroutine for each of them. Try yours when it is done:
//
//	ln, _ := net.Listen("tcp", "localhost:7000")
//	Serve(ln, strings.ToUpper)
//
// and in another terminal: nc localhost 7000
//
// YOUR TASK: write Serve.
//
// Check it:  go run . check tcp1
// Stuck?     go run . hint tcp1

package tcp1

import "net"

// Serve answers every line a client sends with handle(line). Many clients can be
// connected at the same time. It returns nil once ln is closed.
func Serve(ln net.Listener, handle func(line string) string) error {
	// TODO
	return nil
}
