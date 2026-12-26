package dns1

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCache(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	calls := 0
	var fail error
	d := &Dialer{TTL: time.Minute, Now: func() time.Time { return now },
		Resolve: func(context.Context, string) ([]string, error) { calls++; return []string{"10.0.0.1"}, fail }}

	fail = errors.New("DNS server busy")
	_, err := d.Lookup(t.Context(), "db.local")
	assert.ErrorIs(t, err, fail)
	fail = nil

	for range 3 {
		ips, err := d.Lookup(t.Context(), "db.local")
		require.NoError(t, err, "the error from before must not be cached")
		assert.Equal(t, []string{"10.0.0.1"}, ips)
	}
	assert.Equal(t, 2, calls, "one failed question and one good one")
	now = now.Add(61 * time.Second)
	d.Lookup(t.Context(), "db.local")
	assert.Equal(t, 3, calls, "the answer was older than its TTL")
	d.Lookup(t.Context(), "web.local")
	assert.Equal(t, 4, calls, "another host is another question")
}

func TestDialTriesAllAddresses(t *testing.T) {
	var tried []string
	d := &Dialer{TTL: time.Minute, Now: time.Now,
		Resolve: func(context.Context, string) ([]string, error) { return []string{"10.0.0.1", "::1", "10.0.0.3"}, nil },
		Connect: func(_ context.Context, addr string) (net.Conn, error) {
			tried = append(tried, addr)
			if addr == "[::1]:443" {
				a, _ := net.Pipe()
				return a, nil
			}
			return nil, errors.New(addr + " refused")
		}}
	conn, err := d.Dial(t.Context(), "shop.example", "443")
	require.NoError(t, err)
	assert.NotNil(t, conn)
	assert.Equal(t, []string{"10.0.0.1:443", "[::1]:443"}, tried)

	d.Connect = func(_ context.Context, addr string) (net.Conn, error) { return nil, errors.New(addr + " refused") }
	_, err = d.Dial(t.Context(), "shop.example", "443")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "10.0.0.1:443 refused")
	assert.Contains(t, err.Error(), "10.0.0.3:443 refused")
}

func TestConcurrentLookups(t *testing.T) {
	d := &Dialer{TTL: time.Minute, Now: time.Now,
		Resolve: func(context.Context, string) ([]string, error) { return []string{"10.0.0.1"}, nil }}
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() { d.Lookup(t.Context(), string(rune('a'+i%4))) })
	}
	wg.Wait()
}
