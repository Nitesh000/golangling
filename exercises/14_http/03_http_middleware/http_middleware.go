// http_middleware: Onion layers
//
// Logging, authentication, tracing: things that every request needs live in
// middleware, functions that wrap a handler in another one.
//
// YOUR TASK: write the three functions.
//
// Check it:  go run . check http_middleware
// Stuck?     go run . hint http_middleware

package httpmiddleware

import (
	"context"
	"net/http"
)

type Middleware func(http.Handler) http.Handler

// Chain wraps h so that the first middleware sees the request first.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	// TODO
	return h
}

type idKey struct{}

// IDFrom returns the request ID stored by the RequestID middleware, or "".
func IDFrom(ctx context.Context) string {
	id, _ := ctx.Value(idKey{}).(string)
	return id
}

// RequestID takes the ID from the header X-Request-ID, or from newID if there
// is none. It stores the ID in the request's context (see IDFrom) and sends it
// back in the response header of the same name.
func RequestID(newID func() string) Middleware {
	return func(next http.Handler) http.Handler {
		// TODO
		return next
	}
}

// Recover answers with status 500 when a handler panics.
func Recover(next http.Handler) http.Handler {
	// TODO
	return next
}
