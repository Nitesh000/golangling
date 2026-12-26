// otel1: OpenTelemetry: follow one request
//
// One click passes through ten services. Which of them was slow? Logs can't tell,
// because each service writes its own. A trace can: every service adds a span, and
// they all share the same trace id, which travels along in a header:
//
//	traceparent: 00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01
//
// OpenTelemetry is the standard for this. Jaeger, Grafana Tempo and all the big
// vendors understand it.
//
// YOUR TASK: write the three functions.
//
// Check it:  go run . check otel1
// Stuck?     go run . hint otel1

package otel1

import (
	"context"
	"net/http"

	"go.opentelemetry.io/otel/trace"
)

// Checkout calls pay in a span "checkout" with the attribute cart.items. If pay
// fails, the span records the error and has the status Error.
func Checkout(ctx context.Context, tracer trace.Tracer, items int, pay func(context.Context) error) error {
	// TODO
	return pay(ctx)
}

// NewRequest creates a GET request that carries the trace of ctx to the next
// service.
func NewRequest(ctx context.Context, url string) (*http.Request, error) {
	// TODO
	return http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
}

// Middleware continues the trace of the caller. It wraps each request in a span
// called like "GET /stock".
func Middleware(tracer trace.Tracer, next http.Handler) http.Handler {
	// TODO
	return next
}
