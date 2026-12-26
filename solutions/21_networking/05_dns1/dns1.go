// dns1: The phone book of the internet (one possible solution)

package dns1

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"
)

type Dialer struct {
	Resolve func(ctx context.Context, host string) ([]string, error)
	Connect func(ctx context.Context, addr string) (net.Conn, error)
	TTL     time.Duration
	Now     func() time.Time

	mu    sync.Mutex
	cache map[string]entry
}

type entry struct {
	ips     []string
	expires time.Time
}

// Lookup returns the addresses of host. It remembers answers for the TTL, but
// not errors. It is safe for concurrent use.
func (d *Dialer) Lookup(ctx context.Context, host string) ([]string, error) {
	d.mu.Lock()
	e, ok := d.cache[host]
	d.mu.Unlock()
	if ok && d.Now().Before(e.expires) {
		return e.ips, nil
	}
	ips, err := d.Resolve(ctx, host) // without the lock: this can be slow
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cache == nil {
		d.cache = map[string]entry{}
	}
	d.cache[host] = entry{ips, d.Now().Add(d.TTL)}
	return ips, nil
}

// Dial connects to the first address of host that works. If none does, the
// error contains the errors of all of them.
func (d *Dialer) Dial(ctx context.Context, host, port string) (net.Conn, error) {
	ips, err := d.Lookup(ctx, host)
	if err != nil {
		return nil, err
	}
	var errs []error
	for _, ip := range ips {
		if err := ctx.Err(); err != nil {
			errs = append(errs, err)
			break
		}
		conn, err := d.Connect(ctx, net.JoinHostPort(ip, port))
		if err == nil {
			return conn, nil
		}
		errs = append(errs, err)
	}
	if len(errs) == 0 {
		return nil, errors.New("no addresses for " + host)
	}
	return nil, errors.Join(errs...)
}
