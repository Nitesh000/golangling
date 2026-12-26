// functional_options: Functional options
//
// NewServer("localhost", 8080, 30, false, nil, 100): what does the 30 mean?
// And what happens to all callers when you add a parameter? Many Go libraries
// (gRPC, zap, ...) use functional options instead:
//
//	New("localhost", WithPort(9000), WithTimeout(time.Second))
//
// YOUR TASK: write New and the three options.
//
//	defaults:     port 8080, timeout 30s, no tags
//	WithPort      an error unless the port is from 1 to 65535
//	WithTimeout   an error unless the timeout is positive
//	WithTags      adds tags; using it twice keeps all of them
//
// Check it:  go run . check functional_options
// Stuck?     go run . hint functional_options

package options

import "time"

type Option func(*Server) error

type Server struct {
	Host    string
	Port    int
	Timeout time.Duration
	Tags    []string
}

func New(host string, opts ...Option) (*Server, error) {
	// TODO
	return &Server{Host: host}, nil
}

func WithPort(port int) Option {
	return func(s *Server) error { return nil } // TODO
}

func WithTimeout(d time.Duration) Option {
	return func(s *Server) error { return nil } // TODO
}

func WithTags(tags ...string) Option {
	return func(s *Server) error { return nil } // TODO
}
