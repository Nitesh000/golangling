package grpcserver

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	pb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func dial(t *testing.T, impl pb.HealthServer) pb.HealthClient {
	lis := bufconn.Listen(1 << 16) // a network that exists only in memory
	srv := grpc.NewServer()
	pb.RegisterHealthServer(srv, impl)
	go srv.Serve(lis)
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///mem", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }))
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	return pb.NewHealthClient(conn)
}

func TestHealth(t *testing.T) {
	s := New()
	s.Set("payments", true)
	s.Set("search", false)
	c := dial(t, s)

	r, err := c.Check(t.Context(), &pb.HealthCheckRequest{Service: "payments"})
	require.NoError(t, err)
	assert.Equal(t, pb.HealthCheckResponse_SERVING, r.GetStatus())
	r, err = c.Check(t.Context(), &pb.HealthCheckRequest{Service: "search"})
	require.NoError(t, err)
	assert.Equal(t, pb.HealthCheckResponse_NOT_SERVING, r.GetStatus())
	_, err = c.Check(t.Context(), &pb.HealthCheckRequest{Service: "ghost"})
	assert.Equal(t, codes.NotFound, status.Code(err), "error: %v", err)

	l, err := c.List(t.Context(), &pb.HealthListRequest{})
	require.NoError(t, err)
	require.Len(t, l.GetStatuses(), 2)
	assert.Equal(t, pb.HealthCheckResponse_NOT_SERVING, l.GetStatuses()["search"].GetStatus())
}
