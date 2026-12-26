package udp1

import (
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// server loses the first packets and answers the others.
func server(t *testing.T, lose int32) (addr string, received *atomic.Int32) {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { pc.Close() })
	received = &atomic.Int32{}
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			if received.Add(1) > lose {
				pc.WriteTo([]byte("echo "+string(buf[:n])), from)
			}
		}
	}()
	return pc.LocalAddr().String(), received
}

func TestAnswer(t *testing.T) {
	addr, received := server(t, 0)
	got, err := Ask(addr, "hi", 3, 2*time.Second)
	require.NoError(t, err)
	assert.Equal(t, "echo hi", got)
	assert.EqualValues(t, 1, received.Load(), "one packet is enough if nothing gets lost")
}

func TestLostPackets(t *testing.T) {
	addr, received := server(t, 2)
	got, err := Ask(addr, "hi", 3, 100*time.Millisecond)
	require.NoError(t, err)
	assert.Equal(t, "echo hi", got)
	assert.EqualValues(t, 3, received.Load())
}

func TestSilence(t *testing.T) {
	addr, received := server(t, 1000)
	_, err := Ask(addr, "hi", 2, 50*time.Millisecond)
	assert.ErrorIs(t, err, ErrNoAnswer)
	assert.Eventually(t, func() bool { return received.Load() == 2 }, time.Second, 5*time.Millisecond)
}
