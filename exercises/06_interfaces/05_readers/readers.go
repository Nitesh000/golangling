// readers: Plug into io.Reader
//
// Files, network connections, HTTP bodies, compressors: in Go they all speak
// the same two tiny interfaces.
//
//	type Reader interface { Read(p []byte) (n int, err error) }
//	type Writer interface { Write(p []byte) (n int, err error) }
//
// Because the interfaces are small, you can wrap one in another like pipes.
//
// YOUR TASK: write a reader that shouts and a writer that counts.
//
// Check it:  go run . check readers
// Stuck?     go run . hint readers

package readers

import "io"

// ShoutReader passes on what it reads from r with a-z turned into A-Z.
type ShoutReader struct{ r io.Reader }

func NewShoutReader(r io.Reader) *ShoutReader { return &ShoutReader{r} }

func (s *ShoutReader) Read(p []byte) (int, error) {
	// TODO: read from s.r, then change the bytes that arrived.
	// 'a' - 'A' is the distance between a small and a capital letter.
	return 0, io.EOF
}

// CountingWriter passes everything on to w and counts the bytes written.
type CountingWriter struct {
	w     io.Writer
	Bytes int
}

func NewCountingWriter(w io.Writer) *CountingWriter { return &CountingWriter{w: w} }

func (c *CountingWriter) Write(p []byte) (int, error) {
	// TODO
	return len(p), nil
}
