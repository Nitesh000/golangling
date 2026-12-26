// dns1: The phone book of the internet
//
// Before a connection there is a question: which address belongs to this name?
// net.Dial asks for you, but it is good to know what it does. Answers may be
// remembered for a while (the TTL), and one name can have many addresses.
//
// In a real program Resolve is net.DefaultResolver.LookupHost.
//
// YOUR TASK: write Lookup with a cache, and Dial.
//
// Check it:  go run . check dns1
// Stuck?     go run . hint dns1

package dns1

import (
	"context"
	"net"
	"time"
)

type Dialer struct {
	Resolve func(ctx context.Context, host string) ([]string, error)
	Connect func(ctx context.Context, addr string) (net.Conn, error)
	TTL     time.Duration
	Now     func() time.Time

	// TODO: the cache
}

// Lookup returns the addresses of host. It remembers answers for the TTL, but
// not errors. It is safe for concurrent use.
func (d *Dialer) Lookup(ctx context.Context, host string) ([]string, error) {
	// TODO
	return nil, nil
}

// Dial connects to the first address of host that works. If none does, the
// error contains the errors of all of them.
func (d *Dialer) Dial(ctx context.Context, host, port string) (net.Conn, error) {
	// TODO
	return nil, nil
}
