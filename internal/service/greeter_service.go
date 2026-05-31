package service

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	pb "grpc-gateway-circuit-breaker-go/pkg/proto" // Import generated protobuf

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GreeterServer implements the Greeter service from the protobuf definition.
type GreeterServer struct {
	pb.UnimplementedGreeterServer
	failureRate float64
	latency     time.Duration
	logger      *log.Logger
	rng         *rand.Rand
}

// NewGreeterServer creates a new GreeterServer with configurable failure rate and latency.
func NewGreeterServer(failureRate float64, latency time.Duration, logger *log.Logger) *GreeterServer {
	if logger == nil {
		logger = log.Default()
	}
	return &GreeterServer{
		failureRate: failureRate,
		latency:     latency,
		logger:      logger,
		rng:         rand.New(rand.NewSource(time.Now().UnixNano())), // Seed for random failures
	}
}

// SayHello implements the GreeterServer.SayHello RPC method.
func (s *GreeterServer) SayHello(ctx context.Context, in *pb.HelloRequest) (*pb.HelloReply, error) {
	s.logger.Printf("Received: %v", in.GetName())

	// Simulate latency
	if s.latency > 0 {
		time.Sleep(s.latency)
		s.logger.Printf("Simulated %s latency for %s", s.latency, in.GetName())
	}

	// Simulate failure based on failureRate
	if s.rng.Float64() < s.failureRate {
		s.logger.Printf("Simulating failure for %s", in.GetName())
		return nil, status.Errorf(codes.Internal, "simulated internal error for %s", in.GetName())
	}

	message := fmt.Sprintf("Hello %s from Greeter Backend Service!", in.GetName())
	return &pb.HelloReply{Message: message}, nil
}
