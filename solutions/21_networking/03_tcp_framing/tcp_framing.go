// tcp_framing: Bug hunt: half a message (one possible solution)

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
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(header)
	if n > MaxSize {
		return nil, ErrTooBig
	}
	msg := make([]byte, n)
	if _, err := io.ReadFull(r, msg); err != nil {
		if errors.Is(err, io.EOF) {
			err = io.ErrUnexpectedEOF // the header promised more
		}
		return nil, err
	}
	return msg, nil
}
