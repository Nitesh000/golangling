package readers

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestShoutReader(t *testing.T) {
	got, err := io.ReadAll(NewShoutReader(strings.NewReader("Hello, gopher 7!")))
	if err != nil || string(got) != "HELLO, GOPHER 7!" {
		t.Errorf("got %q, %v, want %q", got, err, "HELLO, GOPHER 7!")
	}
	// The same source, but it hands out one byte at a time.
	got, _ = io.ReadAll(NewShoutReader(iotest.OneByteReader(strings.NewReader("abc"))))
	if string(got) != "ABC" {
		t.Errorf("with a slow source got %q, want %q", got, "ABC")
	}
}

func TestCountingWriter(t *testing.T) {
	var sb strings.Builder
	w := NewCountingWriter(&sb)
	fmt.Fprintf(w, "hello %d", 42)
	io.WriteString(w, "!")
	if sb.String() != "hello 42!" || w.Bytes != 9 {
		t.Errorf("passed on %q and counted %d, want %q and 9", sb.String(), w.Bytes, "hello 42!")
	}
}

type brokenPipe struct{}

func (brokenPipe) Write(p []byte) (int, error) { return 2, errors.New("broken pipe") }

func TestCountingWriterError(t *testing.T) {
	w := NewCountingWriter(brokenPipe{})
	n, err := w.Write([]byte("hello"))
	if n != 2 || err == nil || w.Bytes != 2 {
		t.Errorf("when only 2 bytes get through: n = %d, err = %v, Bytes = %d, want 2, the error, 2", n, err, w.Bytes)
	}
}
