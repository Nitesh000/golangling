// event_loop: How epoll serves 10,000 clients
//
// One thread per client doesn't scale to 10,000 clients. The trick is to never
// wait for ONE client. Instead the kernel is asked: "who has something for me?"
// Linux calls this epoll, macOS kqueue. nginx, Node.js and Redis work like that,
// and so does Go: when a goroutine reads from a socket without data, the runtime
// parks it and lets its own event loop wake it up.
//
// Here you write such a loop, for the little kernel in kernel_test.go.
//
// YOUR TASK: write Run.
//
// Check it:  go run . check event_loop
// Stuck?     go run . hint event_loop

package eventloop

import "errors"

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
	// TODO
	_ = buf
}
