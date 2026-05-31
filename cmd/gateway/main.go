package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"grpc-gateway-circuit-breaker-go/pkg/config"
	"grpc-gateway-circuit-breaker-go/pkg/gateway"
	"grpc-gateway-circuit-breaker-go/internal/middleware"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Setup logger
	logger := log.New(os.Stdout, "[GATEWAY] ", log.LstdFlags|log.Lshortfile)

	logger.Printf("Starting gRPC Gateway on port %d...", cfg.GatewayPort)
	logger.Printf("Backend Greeter Service Address: %s", cfg.GreeterBackendAddr)
	logger.Printf("Circuit Breaker Settings: MinRequests=%d, FailureThreshold=%.2f, Timeout=%dms, Interval=%dms, MaxRequests=%d",
		cfg.CircuitBreaker.MinRequests, cfg.CircuitBreaker.FailureThreshold, cfg.CircuitBreaker.TimeoutMs, cfg.CircuitBreaker.IntervalMs, cfg.CircuitBreaker.MaxRequests)

	// Create a listener for the gateway server
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GatewayPort))
	if err != nil {
		logger.Fatalf("failed to listen: %v", err)
	}

	// Create a gRPC client connection to the backend Greeter service
	// This connection will be used by the gateway to forward requests.
	backendConn, err := grpc.Dial(
		cfg.GreeterBackendAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(), // Block until the connection is established
	)
	if err != nil {
		logger.Fatalf("failed to connect to greeter backend: %v", err)
	}
	defer backendConn.Close()
	logger.Printf("Successfully connected to greeter backend at %s", cfg.GreeterBackendAddr)

	// Initialize the gRPC Gateway service with circuit breaker
	gatewayService, err := gateway.NewGatewayService(cfg, backendConn, logger)
	if err != nil {
		logger.Fatalf("failed to create gateway service: %v", err)
	}

	// Setup gRPC server with interceptors
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			middleware.LoggingUnaryInterceptor(logger),
			middleware.RecoveryUnaryInterceptor(logger),
		),
	)

	// Register the gateway service with the gRPC server
	gatewayService.Register(grpcServer)

	// Start the gRPC server
	go func() {
		logger.Printf("gRPC Gateway server listening on %s", lis.Addr())
		if err := grpcServer.Serve(lis); err != nil {
			logger.Fatalf("failed to serve: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Println("Shutting down gRPC Gateway server...")
	grpcServer.GracefulStop()
	logger.Println("gRPC Gateway server stopped.")
}
