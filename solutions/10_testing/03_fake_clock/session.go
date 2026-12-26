package fakeclock

import (
	"errors"
	"time"
)

// Timeout is how long a session lives without activity.
const Timeout = 30 * time.Minute

var ErrExpired = errors.New("session expired")

// Session expires when it isn't touched for a while.
type Session struct {
	now  func() time.Time
	last time.Time
}

// NewSession starts a session. Real code passes time.Now.
func NewSession(now func() time.Time) *Session {
	return &Session{now: now, last: now()}
}

func (s *Session) Expired() bool { return s.now().Sub(s.last) >= Timeout }

// Touch records activity, which starts the timeout again.
func (s *Session) Touch() error {
	if s.Expired() {
		return ErrExpired
	}
	s.last = s.now()
	return nil
}
