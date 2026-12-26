package grpcinterceptor

import (
	"context"
	"net"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	pb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type health struct{ pb.UnimplementedHealthServer }

func (health) Check(_ context.Context, r *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	if r.GetService() == "bomb" {
		panic("password=hunter2")
	}
	return &pb.HealthCheckResponse{Status: pb.HealthCheckResponse_SERVING}, nil
}

func TestServer(t *testing.T) {
	// If a panic escapes, the whole test program crashes, so look here first.
	_, err := Recover()(t.Context(), nil, &grpc.UnaryServerInfo{}, func(ctx context.Context, _ any) (_ any, err error) {
		return nil, nil
	})
	require.NoError(t, err)
	func() {
		defer func() { require.Nil(t, recover(), "Recover lets the panic through") }()
		_, err := Recover()(t.Context(), nil, &grpc.UnaryServerInfo{}, func(context.Context, any) (any, error) { panic("x") })
		require.Equal(t, codes.Internal, status.Code(err))
	}()

	var mu sync.Mutex
	var logged []codes.Code
	srv := NewServer("t0ken", func(method string, c codes.Code) {
		mu.Lock()
		defer mu.Unlock()
		assert.Equal(t, "/grpc.health.v1.Health/Check", method)
		logged = append(logged, c)
	})
	lis := bufconn.Listen(1 << 16)
	pb.RegisterHealthServer(srv, health{})
	go srv.Serve(lis)
	defer srv.Stop()
	conn, err := grpc.NewClient("passthrough:///mem", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }))
	require.NoError(t, err)
	defer conn.Close()
	c := pb.NewHealthClient(conn)

	call := func(auth, service string) error {
		ctx := t.Context()
		if auth != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "authorization", auth)
		}
		_, err := c.Check(ctx, &pb.HealthCheckRequest{Service: service})
		return err
	}
	assert.Equal(t, codes.OK, status.Code(call("Bearer t0ken", "ok")))
	assert.Equal(t, codes.Unauthenticated, status.Code(call("", "bomb")))
	assert.Equal(t, codes.Unauthenticated, status.Code(call("Bearer nope", "ok")))
	if t.Failed() {
		return
	}
	err = call("Bearer t0ken", "bomb")
	assert.Equal(t, codes.Internal, status.Code(err))
	assert.NotContains(t, err.Error(), "hunter2", "the panic message must stay inside")

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, []codes.Code{codes.OK, codes.Unauthenticated, codes.Unauthenticated, codes.Internal}, logged, "logged codes")
}
