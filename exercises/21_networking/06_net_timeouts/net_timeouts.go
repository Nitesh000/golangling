// net_timeouts: Bug hunt: the client who never leaves
//
// Every connection costs memory and a file descriptor. A client that connects
// and then says nothing holds on to them for ever. A few thousand of those bring
// the server down, and no hacking skills are needed. (The attack has a name:
// slowloris.)
//
// YOUR TASK: throw out clients who send nothing, or don't read their answer, for
// longer than idle. Clients who keep talking may stay as long as they like.
//
// Check it:  go run . check net_timeouts
// Stuck?     go run . hint net_timeouts

package nettimeouts

import (
	"bufio"
	"io"
	"net"
	"time"
)

// Serve echoes lines until the client leaves or is idle for too long.
func Serve(conn net.Conn, idle time.Duration) error {
	defer conn.Close()
	r := bufio.NewReader(conn)
	for {
		line, err := r.ReadString('\n')
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := io.WriteString(conn, line); err != nil {
			return err
		}
	}
}
