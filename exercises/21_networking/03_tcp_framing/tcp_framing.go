// tcp_framing: Bug hunt: half a message
//
// TCP delivers a stream of bytes, not messages. So every protocol has to say
// where a message ends. Here each one starts with its length, in 4 bytes:
//
//	00 00 00 05 h e l l o
//
// It works on the developer's computer. In production messages arrive garbled,
// and one day a single client made the server run out of memory.
//
// YOUR TASK: repair ReadMessage. A clean end of the connection is io.EOF, an end
// in the middle of a message is io.ErrUnexpectedEOF.
//
// Check it:  go run . check tcp_framing
// Stuck?     go run . hint tcp_framing

package tcpframing

import (
	"encoding/binary"
	"errors"
	"io"
)

const MaxSize = 1 << 20

var ErrTooBig = errors.New("message too big")

func WriteMessage(w io.Writer, msg []byte) error {
	if len(msg) > MaxSize {
		return ErrTooBig
	}
	// One Write for both parts, so that no small packet goes out first.
	buf := binary.BigEndian.AppendUint32(make([]byte, 0, 4+len(msg)), uint32(len(msg)))
	_, err := w.Write(append(buf, msg...))
	return err
}

func ReadMessage(r io.Reader) ([]byte, error) {
	header := make([]byte, 4)
	if _, err := r.Read(header); err != nil {
		return nil, err
	}
	msg := make([]byte, binary.BigEndian.Uint32(header))
	if _, err := r.Read(msg); err != nil {
		return nil, err
	}
	return msg, nil
}
