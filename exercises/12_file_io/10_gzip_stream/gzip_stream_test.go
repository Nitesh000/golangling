package gzipstream

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func compress(t *testing.T, text string) []byte {
	t.Helper()
	var buf bytes.Buffer
	if _, err := Compress(&buf, strings.NewReader(text)); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestRoundTrip(t *testing.T) {
	text := strings.Repeat("gophers dig tunnels. ", 5000)
	small := compress(t, text)
	if len(small) == 0 || len(small) > len(text)/10 {
		t.Errorf("%d bytes became %d, that isn't well compressed", len(text), len(small))
	}
	var out strings.Builder
	if err := Decompress(&out, bytes.NewReader(small), int64(len(text))); err != nil {
		t.Errorf("Decompress: %v. Is the compressed data complete?", err)
	}
	if out.String() != text {
		t.Errorf("got %d bytes back, want the original %d", out.Len(), len(text))
	}
}

func TestChecksum(t *testing.T) {
	const want = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if got, err := Compress(io.Discard, strings.NewReader("hello")); got != want || err != nil {
		t.Errorf("the checksum of \"hello\" is %q, %v\nwant %q", got, err, want)
	}
}

func TestBomb(t *testing.T) {
	bomb := compress(t, strings.Repeat("0", 10<<20))
	var out bytes.Buffer
	if err := Decompress(&out, bytes.NewReader(bomb), 1000); !errors.Is(err, ErrTooBig) {
		t.Errorf("unpacking 10 MB with a limit of 1000 bytes: err = %v, want ErrTooBig", err)
	}
	if out.Len() > 1001 {
		t.Errorf("Decompress wrote %d bytes before it stopped", out.Len())
	}
}

func TestProblemsAreReported(t *testing.T) {
	broken := errors.New("cable unplugged")
	if _, err := Compress(io.Discard, iotest.ErrReader(broken)); !errors.Is(err, broken) {
		t.Errorf("a broken source: err = %v", err)
	}
	if err := Decompress(io.Discard, strings.NewReader("this is not gzip"), 1000); err == nil {
		t.Error("data that isn't gzip returned no error")
	}
	if data := compress(t, "a file that was cut off"); len(data) > 10 {
		if err := Decompress(io.Discard, bytes.NewReader(data[:len(data)-10]), 1000); err == nil {
			t.Error("half a gzip file returned no error")
		}
	}
}
