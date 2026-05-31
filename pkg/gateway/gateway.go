package gateway

import (
	"context"
	"log"
	"time"

	"grpc-gateway-circuit-breaker-go/pkg/circuitbreaker"
	"grpc-gateway-circuit-breaker-go/pkg/config"
	pb "grpc-gateway-circuit-breaker-go/pkg/proto" // Import generated protobuf

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GatewayService implements the gRPC Greeter service, acting as a proxy.
type GatewayService struct {
	pb.UnimplementedGreeterServer // Required for forward compatibility
	greeterClient              pb.GreeterClient
	greeterCircuitBreaker      *circuitbreaker.CircuitBreaker
	logger                     *log.Logger
}

// NewGatewayService creates a new GatewayService instance.
func NewGatewayService(cfg *config.Config, backendConn *grpc.ClientConn, logger *log.Logger) (*GatewayService, error) {
	if logger == nil {
		logger = log.Default()
	}

	// Initialize Greeter backend client
	greeterClient := pb.NewGreeterClient(backendConn)

	// Initialize circuit breaker for Greeter service
	cbSettings := circuitbreaker.Settings{
		Name:             "GreeterService",
		MaxRequests:      cfg.CircuitBreaker.MaxRequests,
		Interval:         time.Duration(cfg.CircuitBreaker.IntervalMs) * time.Millisecond,
		Timeout:          time.Duration(cfg.CircuitBreaker.TimeoutMs) * time.Millisecond,
		MinRequests:      cfg.CircuitBreaker.MinRequests,
		FailureThreshold: cfg.CircuitBreaker.FailureThreshold,
	}
	greeterCB := circuitbreaker.NewCircuitBreaker(cbSettings, logger)

	return &GatewayService{
		greeterClient:         greeterClient,
		greeterCircuitBreaker: greeterCB,
		logger:                logger,
	},
	nil
}

// Register registers the GatewayService with the gRPC server.
func (s *GatewayService) Register(grpcServer *grpc.Server) {
	pb.RegisterGreeterServer(grpcServer, s)
	s.logger.Printf("Gateway Greeter service registered.")
}

// SayHello implements the GreeterServer interface, proxying to the backend.
func (s *GatewayService) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	s.logger.Printf("Gateway received SayHello request for: %s", req.GetName())

	// Use the circuit breaker to wrap the backend call
	result, err := s.greeterCircuitBreaker.Execute(req, func() (interface{}, error) {
		// Forward the request to the backend Greeter service
		backendCtx, cancel := context.WithTimeout(ctx, 5*time.Second) // Add a timeout for backend calls
		defer cancel()

		backendReply, err := s.greeterClient.SayHello(backendCtx, req)
		if err != nil {
			s.logger.Printf("Error calling backend Greeter service: %v", err)
			return nil, err // Return backend error to circuit breaker
		}
		return backendReply, nil
	})

	if err != nil {
		// If the circuit breaker is open, return a specific error
		if s.greeterCircuitBreaker.IsOpen() {
			s.logger.Printf("Circuit Breaker is OPEN for GreeterService. Request rejected.")
			return nil, status.Errorf(codes.Unavailable, "greeter service is unavailable (circuit breaker open)")
		}
		// Otherwise, return the underlying error from the backend or circuit breaker execution
		s.logger.Printf("Error from circuit breaker execution for GreeterService: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to call greeter service: %v", err)
	}

	reply, ok := result.(*pb.HelloReply)
	if !ok {
		s.logger.Printf("Type assertion failed for backend reply. Expected *pb.HelloReply, got %T", result)
		return nil, status.Errorf(codes.Internal, "unexpected response type from backend")
	}

	s.logger.Printf("Successfully proxied SayHello for %s. Backend message: %s", req.GetName(), reply.GetMessage())
	return reply, nil
}
