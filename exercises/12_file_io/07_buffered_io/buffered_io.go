// buffered_io: A thousand trips to the shop
//
// You need a thousand carrots. You wouldn't walk to the shop a thousand times,
// but that is what this code does: every line is a separate trip to the
// operating system. Measure it:
//
//	go test -bench=. ./exercises/12_file_io/07_buffered_io
//
// YOUR TASK: get the same results with far fewer calls to Write and Read.
//
// Check it:  go run . check buffered_io
// Stuck?     go run . hint buffered_io

package bufferedio

import (
	"errors"
	"fmt"
	"io"
)

// WriteNumbers writes the numbers 1 to n, one per line.
func WriteNumbers(w io.Writer, n int) error {
	for i := range n {
		if _, err := fmt.Fprintln(w, i+1); err != nil {
			return err
		}
	}
	return nil
}

// CountLines counts the line breaks in r.
func CountLines(r io.Reader) (int, error) {
	lines := 0
	buf := make([]byte, 1)
	for {
		n, err := r.Read(buf)
		if n > 0 && buf[0] == '\n' {
			lines++
		}
		if errors.Is(err, io.EOF) {
			return lines, nil
		}
		if err != nil {
			return lines, err
		}
	}
}
