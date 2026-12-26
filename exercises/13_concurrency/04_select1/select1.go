// select1: Whoever comes first
//
// select is a switch for channels:
//
//	select {
//	case v := <-a:
//	case b <- 1:
//	case <-time.After(time.Second): // too slow
//	default:                        // nothing ready right now
//	}
//
// YOUR TASK: write the three functions.
//
// Check it:  go run . check select1
// Stuck?     go run . hint select1

package select1

import (
	"errors"
	"time"
)

var ErrTimeout = errors.New("timeout")

// Receive waits for a value, but at most d.
func Receive(ch <-chan string, d time.Duration) (string, error) {
	// TODO
	return "", nil
}

// TrySend sends v if that is possible right now. It never waits.
func TrySend(ch chan<- string, v string) bool {
	// TODO
	return false
}

// Fastest asks all servers at once and returns the first answer. The others
// must not get stuck forever.
func Fastest(servers ...func() string) string {
	// TODO
	return ""
}
