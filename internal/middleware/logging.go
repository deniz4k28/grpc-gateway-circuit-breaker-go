package middleware

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
)

// LoggingUnaryInterceptor returns a new unary server interceptor that logs the gRPC calls.
func LoggingUnaryInterceptor(logger *log.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		// Call the next handler
		resp, err := handler(ctx, req)
		duration := time.Since(start);

		if err != nil {
			logger.Printf("RPC FAILED - Method: %s, Duration: %s, Error: %v",
				info.FullMethod, duration, err)
		} else {
			logger.Printf("RPC SUCCESS - Method: %s, Duration: %s",
				info.FullMethod, duration)
		}
		return resp, err
	}
}
