// grpc_client: Deadlines and codes
//
// The network fails. A good client limits how long it waits and knows which
// errors deserve a second chance.
//
// YOUR TASK: write IsUp.
//
//	true, nil     the service is SERVING
//	false, nil    it is NOT_SERVING, or unknown to the server (NotFound)
//	false, error  anything else
//
// Try again, up to `attempts` calls in total, only if the code is Unavailable.
// All calls together may take at most `timeout`.
//
// Check it:  go run . check grpc_client
// Stuck?     go run . hint grpc_client

package grpcclient

import (
	"context"
	"time"

	pb "google.golang.org/grpc/health/grpc_health_v1"
)

func IsUp(ctx context.Context, c pb.HealthClient, service string, attempts int, timeout time.Duration) (bool, error) {
	// TODO
	return false, nil
}
