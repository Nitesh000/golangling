// functional_options: Functional options (one possible solution)

package options

import (
	"fmt"
	"time"
)

type Option func(*Server) error

type Server struct {
	Host    string
	Port    int
	Timeout time.Duration
	Tags    []string
}

func New(host string, opts ...Option) (*Server, error) {
	s := &Server{Host: host, Port: 8080, Timeout: 30 * time.Second}
	for _, opt := range opts {
		if err := opt(s); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func WithPort(port int) Option {
	return func(s *Server) error {
		if port < 1 || port > 65535 {
			return fmt.Errorf("port %d is not between 1 and 65535", port)
		}
		s.Port = port
		return nil
	}
}

func WithTimeout(d time.Duration) Option {
	return func(s *Server) error {
		if d <= 0 {
			return fmt.Errorf("timeout must be positive, got %v", d)
		}
		s.Timeout = d
		return nil
	}
}

func WithTags(tags ...string) Option {
	return func(s *Server) error {
		s.Tags = append(s.Tags, tags...)
		return nil
	}
}
