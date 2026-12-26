// mini_redis: Your own Redis
//
// Redis is a map behind a TCP connection, with a protocol you can read. That is the
// secret of its speed. Yours will speak the same language, so real clients work with
// it: the tests use go-redis. When it is done, start it with a small main function
// and try redis-cli, if you have it.
//
// YOUR TASK: write Serve with these commands:
//
//	PING                  +PONG
//	SET key value         +OK        also: SET key value PX milliseconds
//	GET key               the value, or nil
//	DEL key...            how many of them existed
//	INCR key              the new number. A missing key counts as 0
//
// Unknown commands, a wrong number of arguments, and INCR on a text are answered with
// "-ERR ..." and the connection stays open. Garbage closes it.
//
// Check it:  go run . check mini_redis
// Stuck?     go run . hint mini_redis

package miniredis

import (
	"net"
	"time"
)

type Server struct {
	Now func() time.Time

	// TODO
}

func New() *Server {
	return &Server{Now: time.Now}
}

// Serve accepts connections until ln is closed. Then it returns nil.
func (s *Server) Serve(ln net.Listener) error {
	// TODO
	return nil
}
