// cancel_tree: Stop everything below
//
// Contexts form a tree. If you cancel one, all below it are cancelled, but never
// those above. That way a single click on "stop" ends a query three services
// away. Since Go 1.21 you can also say why, and detach work that has to finish.
//
// YOUR TASK: write the three functions.
//
// Check it:  go run . check cancel_tree
// Stuck?     go run . hint cancel_tree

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
	// TODO
	return parent, func() {}
}

// Process calls work, and then always audit, whose context still has the values
// of ctx but isn't cancelled with it. audit has at most one second. If ctx was
// cancelled while work was running, Process returns the cause of that,
// otherwise the error of work.
func Process(ctx context.Context, work, audit func(context.Context) error) error {
	// TODO
	return nil
}

// CloseOnDone closes c once ctx is done. This wakes up a Read that knows nothing
// about contexts. After a call to stop c stays open.
func CloseOnDone(ctx context.Context, c io.Closer) (stop func()) {
	// TODO
	return func() {}
}
