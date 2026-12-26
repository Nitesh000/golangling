// grpc_client: Deadlines and codes (one possible solution)

package grpcclient

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	pb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

func IsUp(ctx context.Context, c pb.HealthClient, service string, attempts int, timeout time.Duration) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var err error
	for range attempts {
		var resp *pb.HealthCheckResponse
		resp, err = c.Check(ctx, &pb.HealthCheckRequest{Service: service})
		switch status.Code(err) {
		case codes.OK:
			return resp.GetStatus() == pb.HealthCheckResponse_SERVING, nil
		case codes.NotFound:
			return false, nil
		case codes.Unavailable:
			continue // real clients pause here; see the retry exercise
		default:
			return false, err
		}
	}
	return false, err
}
