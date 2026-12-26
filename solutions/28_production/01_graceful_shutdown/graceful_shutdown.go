// graceful_shutdown: Leave no request behind (one possible solution)

package shutdown

import (
	"context"
	"net"
	"net/http"
	"time"
)

func Serve(ctx context.Context, l net.Listener, h http.Handler, grace time.Duration) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(l) }()

	select {
	case err := <-failed:
		return err // it didn't even get to the shutdown
	case <-ctx.Done():
	}
	// ctx is over, but the shutdown itself needs time.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		srv.Close()
		return err
	}
	return nil
}
