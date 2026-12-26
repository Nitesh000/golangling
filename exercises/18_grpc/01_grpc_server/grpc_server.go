// grpc_server: Your first gRPC server
//
// With gRPC you describe a service in a .proto file, and protoc generates the
// client and the server interface. The standard health service looks like this:
//
//	service Health {
//	  rpc Check(HealthCheckRequest) returns (HealthCheckResponse);
//	  rpc List(HealthListRequest) returns (HealthListResponse);
//	}
//	message HealthCheckRequest  { string service = 1; }
//	message HealthCheckResponse { ServingStatus status = 1; }
//
// Kubernetes asks exactly this service whether your program is alive.
//
// YOUR TASK: implement it.
//
// Check it:  go run . check grpc_server
// Stuck?     go run . hint grpc_server

package grpcserver

import (
	"context"
	"sync"

	pb "google.golang.org/grpc/health/grpc_health_v1"
)

type Server struct {
	// Embedding this answers all methods we don't write with "unimplemented".
	pb.UnimplementedHealthServer

	mu sync.Mutex
	up map[string]bool
}

func New() *Server { return &Server{up: map[string]bool{}} }

// Set records whether a service is up.
func (s *Server) Set(service string, up bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.up[service] = up
}

// TODO: write Check. It answers SERVING or NOT_SERVING, and with the code
// NotFound for services nobody has Set.

// TODO: write List, which returns the status of all services.

var _ context.Context // remove this line once you use context
