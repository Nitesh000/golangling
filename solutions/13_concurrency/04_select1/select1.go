// select1: Whoever comes first (one possible solution)

package select1

import (
	"errors"
	"time"
)

var ErrTimeout = errors.New("timeout")

// Receive waits for a value, but at most d.
func Receive(ch <-chan string, d time.Duration) (string, error) {
	select {
	case v := <-ch:
		return v, nil
	case <-time.After(d):
		return "", ErrTimeout
	}
}

// TrySend sends v if that is possible right now. It never waits.
func TrySend(ch chan<- string, v string) bool {
	select {
	case ch <- v:
		return true
	default:
		return false
	}
}

// Fastest asks all servers at once and returns the first answer. The others
// must not get stuck forever.
func Fastest(servers ...func() string) string {
	answers := make(chan string, len(servers)) // latecomers can still drop off their answer
	for _, ask := range servers {
		go func() { answers <- ask() }()
	}
	return <-answers
}
