// grpc_interceptor: Checkpoint: guard every call
//
// Checkpoint! What middleware is to HTTP, interceptors are to gRPC.
//
// YOUR TASK: write three of them and put them in the right order.
//
//	Log      reports the method and the resulting code of EVERY call, also of
//	         refused ones and of handlers that panicked
//	Recover  turns a panic into the code Internal, without revealing details
//	Auth     wants the metadata "authorization: Bearer <token>", otherwise the
//	         code is Unauthenticated
//
// Check it:  go run . check grpc_interceptor
// Stuck?     go run . hint grpc_interceptor

package grpcinterceptor

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
)

func Log(log func(method string, code codes.Code)) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		// TODO
		return handler(ctx, req)
	}
}

func Recover() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		// TODO
		return handler(ctx, req)
	}
}

func Auth(token string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		// TODO
		return handler(ctx, req)
	}
}

// NewServer returns a server with all three installed.
func NewServer(token string, log func(string, codes.Code)) *grpc.Server {
	// TODO: grpc.ChainUnaryInterceptor(first, second, ...)
	return grpc.NewServer()
}
