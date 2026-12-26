package bufferedio

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

// counter counts the trips.
type counter struct {
	strings.Builder
	calls int
}

func (c *counter) Write(p []byte) (int, error) {
	c.calls++
	return c.Builder.Write(p)
}

type countingReader struct {
	r     *strings.Reader
	calls int
}

func (c *countingReader) Read(p []byte) (int, error) {
	c.calls++
	return c.r.Read(p)
}

func TestWriteNumbers(t *testing.T) {
	var c counter
	if err := WriteNumbers(&c, 3); err != nil || c.String() != "1\n2\n3\n" {
		t.Errorf("WriteNumbers(3) wrote %q, %v", c.String(), err)
	}
	c = counter{}
	if err := WriteNumbers(&c, 10_000); err != nil || strings.Count(c.String(), "\n") != 10_000 {
		t.Errorf("WriteNumbers(10000) wrote %d lines, %v", strings.Count(c.String(), "\n"), err)
	}
	if c.calls > 20 {
		t.Errorf("10000 lines took %d calls to Write, the goal is at most 20", c.calls)
	}
}

var errDiskFull = errors.New("disk full")

type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errDiskFull }

func TestWriteErrorsArrive(t *testing.T) {
	if err := WriteNumbers(fullDisk{}, 3); !errors.Is(err, errDiskFull) {
		t.Errorf("writing to a full disk returned %v", err)
	}
}

func TestCountLines(t *testing.T) {
	c := &countingReader{r: strings.NewReader(strings.Repeat("a line\n", 10_000) + "no break here")}
	if n, err := CountLines(c); n != 10_000 || err != nil {
		t.Errorf("CountLines = %d, %v, want 10000, nil", n, err)
	}
	if c.calls > 50 {
		t.Errorf("reading 70 KB took %d calls to Read, the goal is at most 50", c.calls)
	}
}

// Readers may return the last bytes together with io.EOF, and other errors too.
func TestCountLinesWithDifficultReaders(t *testing.T) {
	if n, err := CountLines(iotest.DataErrReader(strings.NewReader("a\nb\n"))); n != 2 || err != nil {
		t.Errorf("last bytes arrive with io.EOF: CountLines = %d, %v, want 2, nil", n, err)
	}
	if _, err := CountLines(iotest.ErrReader(errDiskFull)); !errors.Is(err, errDiskFull) {
		t.Errorf("a broken reader returned %v", err)
	}
}

func BenchmarkWriteNumbers(b *testing.B) {
	path := filepath.Join(b.TempDir(), "numbers.txt")
	for b.Loop() {
		f, err := os.Create(path)
		if err != nil {
			b.Fatal(err)
		}
		WriteNumbers(f, 10_000)
		f.Close()
	}
}
