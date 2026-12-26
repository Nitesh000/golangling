// cancel_tree: Stop everything below (one possible solution)

package canceltree

import (
	"context"
	"errors"
	"io"
	"time"
)

var ErrShutdown = errors.New("server is shutting down")

// Watch returns a context that is cancelled with the cause ErrShutdown as soon as
// shutdown is closed. Call stop when you no longer need it.
func Watch(parent context.Context, shutdown <-chan struct{}) (ctx context.Context, stop func()) {
	ctx, cancel := context.WithCancelCause(parent)
	go func() {
		select {
		case <-shutdown:
			cancel(ErrShutdown)
		case <-ctx.Done():
		}
	}()
	return ctx, func() { cancel(nil) }
}

// Process calls work, and then always audit, whose context still has the values
// of ctx but isn't cancelled with it. audit has at most one second. If ctx was
// cancelled while work was running, Process returns the cause of that,
// otherwise the error of work.
func Process(ctx context.Context, work, audit func(context.Context) error) error {
	err := work(ctx)
	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	auditErr := audit(auditCtx)
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	if err != nil {
		return err
	}
	return auditErr
}

// CloseOnDone closes c once ctx is done. This wakes up a Read that knows nothing
// about contexts. After a call to stop c stays open.
func CloseOnDone(ctx context.Context, c io.Closer) (stop func()) {
	s := context.AfterFunc(ctx, func() { c.Close() })
	return func() { s() }
}
