// graceful_shutdown: Leave no request behind
//
// On every deployment your server gets the signal to stop. If it just quits,
// customers see errors. A graceful server stops taking new requests, finishes
// the running ones, and then leaves. In main:
//
//	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
//	defer stop()
//	err := Serve(ctx, listener, handler, 10*time.Second)
//
// YOUR TASK: write Serve. It returns nil after a clean shutdown, and an error
// if the server fails or requests don't finish within the grace period.
// Set ReadHeaderTimeout too, or slow clients can occupy your server forever.
//
// Check it:  go run . check graceful_shutdown
// Stuck?     go run . hint graceful_shutdown

package shutdown

import (
	"context"
	"net"
	"net/http"
	"time"
)

func Serve(ctx context.Context, l net.Listener, h http.Handler, grace time.Duration) error {
	// TODO
	return http.Serve(l, h)
}
