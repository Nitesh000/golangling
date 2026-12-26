// readers: Plug into io.Reader (one possible solution)

package readers

import "io"

// ShoutReader passes on what it reads from r with a-z turned into A-Z.
type ShoutReader struct{ r io.Reader }

func NewShoutReader(r io.Reader) *ShoutReader { return &ShoutReader{r} }

func (s *ShoutReader) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	for i, b := range p[:n] {
		if b >= 'a' && b <= 'z' {
			p[i] = b - ('a' - 'A')
		}
	}
	return n, err
}

// CountingWriter passes everything on to w and counts the bytes written.
type CountingWriter struct {
	w     io.Writer
	Bytes int
}

func NewCountingWriter(w io.Writer) *CountingWriter { return &CountingWriter{w: w} }

func (c *CountingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.Bytes += n
	return n, err
}
