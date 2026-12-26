// udp1: Packets that get lost
//
// UDP just sends a packet and hopes for the best. There is no connection, no
// order and no promise that anything arrives. That makes it fast, and it is why
// DNS, games and video calls use it. If you need an answer, ask again.
//
// YOUR TASK: write Ask.
//
// Check it:  go run . check udp1
// Stuck?     go run . hint udp1

package udp1

import (
	"errors"
	"time"
)

var ErrNoAnswer = errors.New("no answer")

// Ask sends question to a UDP address and returns the answer. If none arrives
// within wait, it sends the question again, up to tries times in total. Then it
// gives up with ErrNoAnswer.
func Ask(addr, question string, tries int, wait time.Duration) (string, error) {
	// TODO
	return "", nil
}
