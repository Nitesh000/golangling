// grpc_server: Your first gRPC server (one possible solution)

package grpcserver

import (
	"context"
	"sync"

	"google.golang.org/grpc/codes"
	pb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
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

func response(up bool) *pb.HealthCheckResponse {
	if up {
		return &pb.HealthCheckResponse{Status: pb.HealthCheckResponse_SERVING}
	}
	return &pb.HealthCheckResponse{Status: pb.HealthCheckResponse_NOT_SERVING}
}

func (s *Server) Check(_ context.Context, req *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	up, ok := s.up[req.GetService()]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "unknown service %q", req.GetService())
	}
	return response(up), nil
}

func (s *Server) List(context.Context, *pb.HealthListRequest) (*pb.HealthListResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := &pb.HealthListResponse{Statuses: map[string]*pb.HealthCheckResponse{}}
	for name, up := range s.up {
		out.Statuses[name] = response(up)
	}
	return out, nil
}
