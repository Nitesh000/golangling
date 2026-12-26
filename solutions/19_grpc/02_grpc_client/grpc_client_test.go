package grpcclient

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	pb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

// fake is a client that answers from a script.
type fake struct {
	pb.HealthClient
	calls    int
	answer   func(call int) (pb.HealthCheckResponse_ServingStatus, error)
	deadline bool
}

func (f *fake) Check(ctx context.Context, _ *pb.HealthCheckRequest, _ ...grpc.CallOption) (*pb.HealthCheckResponse, error) {
	f.calls++
	_, f.deadline = ctx.Deadline()
	st, err := f.answer(f.calls)
	if err != nil {
		return nil, err
	}
	return &pb.HealthCheckResponse{Status: st}, nil
}

func TestIsUp(t *testing.T) {
	const up, down = pb.HealthCheckResponse_SERVING, pb.HealthCheckResponse_NOT_SERVING
	fail := func(c codes.Code) error { return status.Error(c, "test") }
	for _, tt := range []struct {
		name   string
		answer func(int) (pb.HealthCheckResponse_ServingStatus, error)
		up     bool
		code   codes.Code
		calls  int
	}{
		{"serving", func(int) (pb.HealthCheckResponse_ServingStatus, error) { return up, nil }, true, codes.OK, 1},
		{"not serving", func(int) (pb.HealthCheckResponse_ServingStatus, error) { return down, nil }, false, codes.OK, 1},
		{"unknown service", func(int) (pb.HealthCheckResponse_ServingStatus, error) { return 0, fail(codes.NotFound) }, false, codes.OK, 1},
		{"hiccup, then fine", func(n int) (pb.HealthCheckResponse_ServingStatus, error) {
			if n < 3 {
				return 0, fail(codes.Unavailable)
			}
			return up, nil
		}, true, codes.OK, 3},
		{"always unavailable", func(int) (pb.HealthCheckResponse_ServingStatus, error) { return 0, fail(codes.Unavailable) }, false, codes.Unavailable, 3},
		{"not allowed", func(int) (pb.HealthCheckResponse_ServingStatus, error) { return 0, fail(codes.PermissionDenied) }, false, codes.PermissionDenied, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := &fake{answer: tt.answer}
			got, err := IsUp(t.Context(), f, "x", 3, time.Minute)
			assert.Equal(t, tt.up, got)
			assert.Equal(t, tt.code, status.Code(err), "code of the error")
			assert.Equal(t, tt.calls, f.calls, "number of calls")
			assert.True(t, f.deadline, "the call had no deadline")
		})
	}
}
