package tcpframing

import (
	"bytes"
	"io"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSlowNetwork(t *testing.T) {
	var wire bytes.Buffer
	for _, m := range []string{"hello", "", "a longer message"} {
		require.NoError(t, WriteMessage(&wire, []byte(m)))
	}
	r := iotest.OneByteReader(&wire) // one byte per Read, as slow networks do
	for _, want := range []string{"hello", "", "a longer message"} {
		got, err := ReadMessage(r)
		require.NoError(t, err)
		assert.Equal(t, want, string(got))
	}
	_, err := ReadMessage(r)
	assert.Equal(t, io.EOF, err, "the connection ended cleanly")
}

func TestCutOff(t *testing.T) {
	for _, wire := range []string{"\x00\x00", "\x00\x00\x00\x05", "\x00\x00\x00\x05hel"} {
		_, err := ReadMessage(bytes.NewReader([]byte(wire)))
		assert.ErrorIs(t, err, io.ErrUnexpectedEOF, "the connection broke after %q", wire)
	}
}

func TestGiant(t *testing.T) {
	_, err := ReadMessage(bytes.NewReader([]byte("\x7f\xff\xff\xffx")))
	assert.ErrorIs(t, err, ErrTooBig)
}
