package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	pb "grpc-gateway-circuit-breaker-go/pkg/proto" // Adjust module path if needed
	"grpc-gateway-circuit-breaker-go/internal/service" // Backend service implementation

	"google.golang.org/grpc"
)

const (
	defaultPort        = "50051"
	defaultFailureRate = "0.0" // 0% failure
	defaultLatencyMs   = "0"   // 0ms latency
)

func main() {
	// Configure backend service behavior via environment variables
	port := os.Getenv("GREETER_SERVICE_PORT")
	if port == "" {
		port = defaultPort
	}

	failureRateStr := os.Getenv("GREETER_SERVICE_FAILURE_RATE")
	if failureRateStr == "" {
		failureRateStr = defaultFailureRate
	}
	failureRate, err := strconv.ParseFloat(failureRateStr, 64)
	if err != nil {
		log.Fatalf("Invalid GREETER_SERVICE_FAILURE_RATE: %v", err)
	}
	if failureRate < 0 || failureRate > 1 {
		log.Fatalf("GREETER_SERVICE_FAILURE_RATE must be between 0.0 and 1.0")
	}

	latencyMsStr := os.Getenv("GREETER_SERVICE_LATENCY_MS")
	if latencyMsStr == "" {
		latencyMsStr = defaultLatencyMs
	}
	latencyMs, err := strconv.Atoi(latencyMsStr)
	if err != nil {
		log.Fatalf("Invalid GREETER_SERVICE_LATENCY_MS: %v", err)
	}

	logger := log.New(os.Stdout, "[BACKEND-GREETER] ", log.LstdFlags|log.Lshortfile)
	logger.Printf("Starting Greeter Backend Service on port %s...", port)
	logger.Printf("Failure Rate: %.2f, Latency: %dms", failureRate, latencyMs)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		logger.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	greeterServer := service.NewGreeterServer(failureRate, time.Duration(latencyMs)*time.Millisecond, logger)
	pb.RegisterGreeterServer(s, greeterServer)

	// Start gRPC server in a goroutine
	go func() {
		logger.Printf("Greeter Backend server listening on %s", lis.Addr())
		if err := s.Serve(lis); err != nil {
			logger.Fatalf("failed to serve: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Println("Shutting down Greeter Backend server...")
	s.GracefulStop()
	logger.Println("Greeter Backend server stopped.")
}
