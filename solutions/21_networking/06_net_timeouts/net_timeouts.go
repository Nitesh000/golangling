// net_timeouts: Bug hunt: the client who never leaves (one possible solution)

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
		// The next line and the answer to it have to be done by then.
		if err := conn.SetDeadline(time.Now().Add(idle)); err != nil {
			return err
		}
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
