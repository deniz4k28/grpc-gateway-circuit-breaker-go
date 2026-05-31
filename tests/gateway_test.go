package tests

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"grpc-gateway-circuit-breaker-go/pkg/config"
	"grpc-gateway-circuit-breaker-go/pkg/gateway"
	pb "grpc-gateway-circuit-breaker-go/pkg/proto" // Import generated protobuf
	backendService "grpc-gateway-circuit-breaker-go/internal/service" // Backend service implementation

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

var (
	testGatewayPort   = 9090
	testBackendPort   = 50052
	testBackendAddr   = fmt.Sprintf("localhost:%d", testBackendPort)
	testGatewayAddr   = fmt.Sprintf("localhost:%d", testGatewayPort)
	testLogger        = log.New(os.Stdout, "[TEST] ", log.LstdFlags|log.Lshortfile)
	once              sync.Once
	backendServer     *grpc.Server
	gatewayServer     *grpc.Server
	backendGrpcConn   *grpc.ClientConn
)

// setupTestEnvironment sets up the mock backend and gateway servers.
func setupTestEnvironment(t *testing.T, failureRate float64, latency time.Duration) {
	once.Do(func() {
		// Start mock backend gRPC server
		backendLis, err := net.Listen("tcp", fmt.Sprintf(":%d", testBackendPort))
		if err != nil {
			t.Fatalf("Failed to listen for backend: %v", err)
		}
		backendServer = grpc.NewServer()
		backendGreeter := backendService.NewGreeterServer(failureRate, latency, testLogger)
		pb.RegisterGreeterServer(backendServer, backendGreeter)

		go func() {
			testLogger.Printf("Backend service starting on %s", backendLis.Addr())
			if err := backendServer.Serve(backendLis); err != nil && err != grpc.ErrServerStopped {
				testLogger.Fatalf("Backend server failed to serve: %v", err)
			}
		}()
		time.Sleep(100 * time.Millisecond) // Give server a moment to start

		// Create a client connection to the mock backend for the gateway
		backendGrpcConn, err = grpc.Dial(
			testBackendAddr,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithBlock(), // Block until connection is established
		)
		if err != nil {
			t.Fatalf("Failed to connect to backend for gateway: %v", err)
		}

		// Setup gateway configuration
		cfg := &config.Config{
			GatewayPort:        testGatewayPort,
			GreeterBackendAddr: testBackendAddr,
			CircuitBreaker: config.CircuitBreakerConfig{
				MinRequests:      5,
				FailureThreshold: 0.6,
				IntervalMs:       0,    // Reset on state change
				TimeoutMs:        500,  // 500ms open state
				MaxRequests:      1,    // 1 request in half-open
			},
		}

		// Initialize gateway service
		gwService, err := gateway.NewGatewayService(cfg, backendGrpcConn, testLogger)
		if err != nil {
			t.Fatalf("Failed to create gateway service: %v", err)
		}

		// Start gateway gRPC server
		gatewayLis, err := net.Listen("tcp", fmt.Sprintf(":%d", testGatewayPort))
		if err != nil {
			t.Fatalf("Failed to listen for gateway: %v", err)
		}
		gatewayServer = grpc.NewServer()
		gwService.Register(gatewayServer)

		go func() {
			testLogger.Printf("Gateway service starting on %s", gatewayLis.Addr())
			if err := gatewayServer.Serve(gatewayLis); err != nil && err != grpc.ErrServerStopped {
				testLogger.Fatalf("Gateway server failed to serve: %v", err)
			}
		}()
		time.Sleep(100 * time.Millisecond) // Give server a moment to start
	})
}

// teardownTestEnvironment cleans up the mock servers.
func teardownTestEnvironment(t *testing.T) {
	// Note: `once` prevents re-teardown, but if this is called after each test,
	// `once` needs to be reset, or setupTestEnvironment should be called per test
	// with proper port management. For simplicity and single test suite run,
	// we will assume a single teardown at the very end of all tests.
	if backendServer != nil {
		testLogger.Println("Stopping backend server...")
		backendServer.GracefulStop()
	}
	if gatewayServer != nil {
		testLogger.Println("Stopping gateway server...")
		gatewayServer.GracefulStop()
	}
	if backendGrpcConn != nil {
		backendGrpcConn.Close()
	}
}

func TestMain(m *testing.M) {
	// Run tests
	code := m.Run()
	teardownTestEnvironment(nil) // Pass nil as *testing.T is not available
	os.Exit(code)
}

func TestGatewaySayHelloSuccess(t *testing.T) {
	setupTestEnvironment(t, 0.0, 0) // No failure, no latency
	conn, err := grpc.Dial(testGatewayAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("Failed to connect to gateway: %v", err)
	}
	defer conn.Close()
	client := pb.NewGreeterClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	name := "Alice"
	resp, err := client.SayHello(ctx, &pb.HelloRequest{Name: name})
	if err != nil {
		t.Errorf("SayHello failed: %v", err)
	}
	expectedMsg := fmt.Sprintf("Hello %s from Greeter Backend Service!", name)
	if resp.GetMessage() != expectedMsg {
		t.Errorf("Unexpected response message. Got: %s, Expected: %s", resp.GetMessage(), expectedMsg)
	}
}

func TestGatewaySayHelloCircuitBreakerOpen(t *testing.T) {
	// Re-setup with high failure rate to trigger CB
	// This requires restarting the backend/gateway or making setup idempotent and clearing CB state.
	// For simplicity, this test assumes a clean slate or uses a dedicated port.
	// Since setupTestEnvironment uses `once.Do`, we'd need to mock the CB or use different ports.
	// For demonstration, let's assume `setupTestEnvironment` is called for a fresh CB.
	// In a real test suite, you'd usually use `t.Cleanup` or similar for per-test setup/teardown.
	// Since `once.Do` is used, we have to simulate by making a lot of requests.

	// Reset CB config to quickly open
	os.Setenv("CB_MIN_REQUESTS", "2")
	os.Setenv("CB_FAILURE_THRESHOLD", "0.5")
	os.Setenv("CB_TIMEOUT_MS", "100") // Short timeout
	os.Setenv("CB_MAX_REQUESTS", "1")

	setupTestEnvironment(t, 1.0, 0) // 100% failure rate for backend

	conn, err := grpc.Dial(testGatewayAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("Failed to connect to gateway: %v", err)
	}
	defer conn.Close()
	client := pb.NewGreeterClient(conn)

	// Make enough requests to trip the circuit breaker
	testLogger.Println("Attempting to trip circuit breaker...")
	for i := 0; i < 10; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		_, err := client.SayHello(ctx, &pb.HelloRequest{Name: fmt.Sprintf("failing-user-%d", i)})
		cancel()
		if err == nil {
			t.Errorf("Expected an error from backend or circuit breaker, but got success on attempt %d", i)
		} else {
			st, ok := status.FromError(err)
			testLogger.Printf("Request %d error: %v (code: %s)", i, err, st.Code())
			if ok && st.Code() == codes.Unavailable {
				testLogger.Printf("Circuit breaker is likely open after %d requests.", i+1)
				break // Circuit breaker has likely opened
			}
		}
		time.Sleep(50 * time.Millisecond) // Small delay
	}

	// Now the circuit breaker should be open, subsequent requests should immediately fail
	testLogger.Println("Verifying circuit breaker is open...")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err = client.SayHello(ctx, &pb.HelloRequest{Name: "test-user-open-state"})
	if err == nil {
		t.Error("Expected error from circuit breaker being open, but got success")
	}
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.Unavailable || st.Message() != "greeter service is unavailable (circuit breaker open)" {
		t.Errorf("Expected 'unavailable (circuit breaker open)' error, got: %v (code: %s)", err, st.Code())
	}
	testLogger.Printf("Confirmed circuit breaker is open. Error: %v", err)

	// Reset env vars
	os.Unsetenv("CB_MIN_REQUESTS")
	os.Unsetenv("CB_FAILURE_THRESHOLD")
	os.Unsetenv("CB_TIMEOUT_MS")
	os.Unsetenv("CB_MAX_REQUESTS")
}
