package otel1

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

// record keeps finished spans in memory. A real program would send them away.
func record(t *testing.T) (trace.Tracer, func() map[string]tracetest.SpanStub) {
	exp := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exp))
	t.Cleanup(func() { tp.Shutdown(context.Background()) })
	return tp.Tracer("test"), func() map[string]tracetest.SpanStub {
		out := map[string]tracetest.SpanStub{}
		for _, s := range exp.GetSpans() {
			out[s.Name] = s
		}
		return out
	}
}

func TestSpan(t *testing.T) {
	tracer, spans := record(t)
	require.NoError(t, Checkout(t.Context(), tracer, 3, func(ctx context.Context) error {
		_, s := tracer.Start(ctx, "pay")
		s.End()
		return nil
	}))
	got := spans()
	require.Contains(t, got, "checkout", "no span with this name was finished")
	assert.Contains(t, got["checkout"].Attributes, attribute.Int("cart.items", 3))
	assert.Equal(t, got["checkout"].SpanContext.SpanID(), got["pay"].Parent.SpanID(), "pay should be a child of checkout")
	assert.NotEqual(t, codes.Error, got["checkout"].Status.Code)
}

func TestError(t *testing.T) {
	tracer, spans := record(t)
	declined := errors.New("card declined")
	assert.ErrorIs(t, Checkout(t.Context(), tracer, 1, func(context.Context) error { return declined }), declined)
	s, ok := spans()["checkout"]
	require.True(t, ok, "the span must end after an error, too")
	assert.Equal(t, codes.Error, s.Status.Code)
	require.Len(t, s.Events, 1, "the error isn't recorded")
	assert.Equal(t, "exception", s.Events[0].Name)
}

func TestAcrossServices(t *testing.T) {
	tracer, spans := record(t)
	stock := httptest.NewServer(Middleware(tracer, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, s := tracer.Start(r.Context(), "query database")
		s.End()
	})))
	require.NoError(t, Checkout(t.Context(), tracer, 1, func(ctx context.Context) error {
		req, err := NewRequest(ctx, stock.URL+"/stock")
		require.NoError(t, err)
		assert.NotEmpty(t, req.Header.Get("traceparent"))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		return resp.Body.Close()
	}))
	stock.Close() // waits for the handler
	got := spans()
	require.Contains(t, got, "GET /stock")
	id := got["checkout"].SpanContext.TraceID()
	assert.True(t, id.IsValid())
	assert.Equal(t, id, got["GET /stock"].SpanContext.TraceID(), "both services should be part of ONE trace")
	assert.Equal(t, got["checkout"].SpanContext.SpanID(), got["GET /stock"].Parent.SpanID())
	assert.Equal(t, got["GET /stock"].SpanContext.SpanID(), got["query database"].Parent.SpanID())
}
