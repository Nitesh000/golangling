// event_loop: How epoll serves 10,000 clients (one possible solution)

package eventloop

import (
	"bytes"
	"errors"
)

// ErrAgain is what a non-blocking read returns instead of waiting. The real one
// is called EAGAIN.
var ErrAgain = errors.New("nothing there right now, try again later")

// Kernel offers three system calls. fd is a file descriptor: the number of an
// open connection.
type Kernel interface {
	// Wait blocks until data has arrived somewhere, and returns those
	// descriptors. It reports new data only ONCE, so read all of it. It returns
	// nothing when all connections are closed.
	Wait() (ready []int)
	// Read never blocks. It returns 0 and no error when the client has left.
	Read(fd int, buf []byte) (int, error)
	Close(fd int)
}

// Run calls onLine for each complete line, without the line break, until all
// clients have left. It closes their connections. Incomplete last lines are
// ignored.
func Run(k Kernel, onLine func(fd int, line string)) {
	buf := make([]byte, 8) // tiny, so you can't get away with one Read
	pending := map[int][]byte{}
	for {
		ready := k.Wait()
		if len(ready) == 0 {
			return
		}
		for _, fd := range ready {
			for {
				n, err := k.Read(fd, buf)
				if errors.Is(err, ErrAgain) {
					break
				}
				if err != nil || n == 0 {
					k.Close(fd)
					delete(pending, fd)
					break
				}
				pending[fd] = append(pending[fd], buf[:n]...)
			}
			for {
				line, rest, found := bytes.Cut(pending[fd], []byte("\n"))
				if !found {
					break
				}
				onLine(fd, string(line))
				pending[fd] = rest
			}
		}
	}
}
