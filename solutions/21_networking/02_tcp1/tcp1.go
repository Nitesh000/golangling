// tcp1: Your first TCP server (one possible solution)

package tcp1

import (
	"bufio"
	"errors"
	"fmt"
	"net"
)

// Serve answers every line a client sends with handle(line). Many clients can be
// connected at the same time. It returns nil once ln is closed.
func Serve(ln net.Listener, handle func(line string) string) error {
	for {
		conn, err := ln.Accept()
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			return err
		}
		go serve(conn, handle)
	}
}

func serve(conn net.Conn, handle func(string) string) {
	defer conn.Close()
	sc := bufio.NewScanner(conn)
	for sc.Scan() {
		if _, err := fmt.Fprintln(conn, handle(sc.Text())); err != nil {
			return // the client is gone
		}
	}
}
