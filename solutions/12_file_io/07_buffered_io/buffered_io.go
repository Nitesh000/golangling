// buffered_io: A thousand trips to the shop (one possible solution)

package bufferedio

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
)

// WriteNumbers writes the numbers 1 to n, one per line.
func WriteNumbers(w io.Writer, n int) error {
	bw := bufio.NewWriter(w)
	for i := range n {
		fmt.Fprintln(bw, i+1) // bw remembers the first error for Flush
	}
	return bw.Flush()
}

// CountLines counts the line breaks in r.
func CountLines(r io.Reader) (int, error) {
	lines := 0
	buf := make([]byte, 32*1024)
	for {
		n, err := r.Read(buf)
		lines += bytes.Count(buf[:n], []byte{'\n'})
		if errors.Is(err, io.EOF) {
			return lines, nil
		}
		if err != nil {
			return lines, err
		}
	}
}
