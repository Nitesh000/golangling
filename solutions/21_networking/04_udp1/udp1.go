// udp1: Packets that get lost (one possible solution)

package udp1

import (
	"errors"
	"net"
	"os"
	"time"
)

var ErrNoAnswer = errors.New("no answer")

// Ask sends question to a UDP address and returns the answer. If none arrives
// within wait, it sends the question again, up to tries times in total. Then it
// gives up with ErrNoAnswer.
func Ask(addr, question string, tries int, wait time.Duration) (string, error) {
	conn, err := net.Dial("udp", addr)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	buf := make([]byte, 64*1024) // no UDP packet is bigger
	for range tries {
		if _, err := conn.Write([]byte(question)); err != nil {
			return "", err
		}
		if err := conn.SetReadDeadline(time.Now().Add(wait)); err != nil {
			return "", err
		}
		n, err := conn.Read(buf)
		if err == nil {
			return string(buf[:n]), nil
		}
		if !errors.Is(err, os.ErrDeadlineExceeded) {
			return "", err
		}
	}
	return "", ErrNoAnswer
}
