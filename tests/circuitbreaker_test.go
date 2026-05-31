package tests

import (
	"errors"
	"log"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"grpc-gateway-circuit-breaker-go/pkg/circuitbreaker"
	"github.com/sony/gobreaker"
)

func TestCircuitBreaker_ClosedToOpen(t *testing.T) {
	logger := log.Default()
	settings := circuitbreaker.Settings{
		Name:             "TestService_ClosedToOpen",
		MaxRequests:      1, // Max 1 request in HALF-OPEN
		Interval:         0, // Reset counts on state transition
		Timeout:          100 * time.Millisecond,
		MinRequests:      5,   // Need at least 5 requests to check failure rate
		FailureThreshold: 0.6, // 60% failure rate to open
	}
	cb := circuitbreaker.NewCircuitBreaker(settings, logger)

	// Make enough successful requests to pass MinRequests without opening
	for i := 0; i < 4; i++ { // 4 successful requests (below MinRequests)
		_, err := cb.Execute(nil, func() (interface{}, error) {
			return "success", nil
		})
		if err != nil {
			t.Fatalf("Expected success, got %v", err)
		}
		if cb.State() != gobreaker.StateClosed {
			t.Fatalf("Expected state CLOSED, got %s after success", cb.State().String())
		}
	}

	// Now introduce failures to hit the MinRequests and FailureThreshold
	var successCount, failureCount atomic.Int32
	var mu sync.Mutex // Protect log output for concurrent test runs

	// Make 10 requests: 5 success, 5 failures. Total 14 requests: 9 success, 5 failures. Failure rate = 5/14 = 0.35 < 0.6
	// Let's ensure failure rate is easily hit
	for i := 0; i < 10; i++ { // Make 10 requests total
		isFailure := i%2 == 0 // Simulate 50% failure rate
		_, err := cb.Execute(nil, func() (interface{}, error) {
			if isFailure {
				failureCount.Add(1)
				return nil, errors.New("simulated error")
			}
			successCount.Add(1)
			return "success", nil
		})

		mu.Lock()
		logger.Printf("Request %d: failure=%t, err=%v, CB state=%s", i, isFailure, err, cb.State().String())
		mu.Unlock()

		if isFailure && err == nil {
			t.Fatalf("Expected error for failure simulation, got nil")
		}
		if !isFailure && err != nil && !errors.Is(err, gobreaker.ErrOpenState) {
			t.Fatalf("Expected success or ErrOpenState, got %v", err)
		}
		time.Sleep(10 * time.Millisecond) // Give a moment for CB state changes
	}

	// After enough failures (10 requests, 5 failures), the CB should transition to OPEN
	if cb.State() != gobreaker.StateOpen {
		// Log counts for debugging
		counts := cb.cb.Counts()
		logger.Printf("Circuit breaker counts: TotalRequests=%d, Failures=%d, Successes=%d, ConsecutiveFailures=%d, ConsecutiveSuccesses=%d",
			counts.Request, counts.TotalFailures, counts.TotalSuccesses, counts.ConsecutiveFailures, counts.ConsecutiveSuccesses)
		logger.Printf("Expected failure ratio threshold: %.2f", settings.FailureThreshold)

		// To ensure opening: need to make more failures
		// If 5 out of 10 requests fail (after initial 4 success), total is 5/14 = 0.35. Still below 0.6. 
		// Let's force more failures to hit threshold.
		for i := 0; i < 10; i++ { // Add 10 more failing requests
			_, err := cb.Execute(nil, func() (interface{}, error) { return nil, errors.New("simulated error to force open") })
			if err == nil {
				t.Fatalf("Expected error to force open, got success")
			}
			time.Sleep(5 * time.Millisecond)
		}

		if cb.State() != gobreaker.StateOpen {
			t.Errorf("Expected circuit breaker to be OPEN after failures, got %s", cb.State().String())
		}
	}
}

func TestCircuitBreaker_OpenToHalfOpenToClosed(t *testing.T) {
	logger := log.Default()
	settings := circuitbreaker.Settings{
		Name:             "TestService_OpenToHalfOpenToClosed",
		MaxRequests:      1, // Only 1 test request in HALF-OPEN state
		Interval:         0,
		Timeout:          100 * time.Millisecond, // Quickly transition from OPEN
		MinRequests:      1,   // Lower min requests for quicker test
		FailureThreshold: 0.1, // Low threshold for easy opening
	}
	cb := circuitbreaker.NewCircuitBreaker(settings, logger)

	// Force circuit to OPEN
	for i := 0; i < 5; i++ { // Make 5 requests, all fail to trigger OPEN
		_, err := cb.Execute(nil, func() (interface{}, error) {
			return nil, errors.New("simulated error to open circuit")
		})
		if err == nil {
			t.Fatalf("Expected error to open circuit, got success")
		}
		time.Sleep(5 * time.Millisecond)
	}

	if cb.State() != gobreaker.StateOpen {
		t.Fatalf("Expected circuit to be OPEN, got %s", cb.State().String())
	}

	// Wait for timeout to transition to HALF-OPEN
	time.Sleep(settings.Timeout + 50*time.Millisecond)

	if cb.State() != gobreaker.StateHalfOpen {
		t.Fatalf("Expected circuit to be HALF-OPEN, got %s", cb.State().String())
	}

	// Send a successful request in HALF-OPEN state
	_, err := cb.Execute(nil, func() (interface{}, error) {
		return "success", nil
	})
	if err != nil {
		t.Fatalf("Expected success in HALF-OPEN state, got %v", err)
	}

	// The circuit should now be CLOSED
	if cb.State() != gobreaker.StateClosed {
		t.Errorf("Expected circuit to be CLOSED after successful half-open request, got %s", cb.State().String())
	}
}

func TestCircuitBreaker_OpenToHalfOpenToOpenAgain(t *testing.T) {
	logger := log.Default()
	settings := circuitbreaker.Settings{
		Name:             "TestService_OpenToHalfOpenToOpenAgain",
		MaxRequests:      1, // Only 1 test request in HALF-OPEN state
		Interval:         0,
		Timeout:          100 * time.Millisecond, // Quickly transition from OPEN
		MinRequests:      1,
		FailureThreshold: 0.1,
	}
	cb := circuitbreaker.NewCircuitBreaker(settings, logger)

	// Force circuit to OPEN
	for i := 0; i < 5; i++ {
		cb.Execute(nil, func() (interface{}, error) {
			return nil, errors.New("simulated error to open circuit")
		})
		time.Sleep(5 * time.Millisecond)
	}
	if cb.State() != gobreaker.StateOpen {
		t.Fatalf("Expected circuit to be OPEN, got %s", cb.State().String())
	}

	// Wait for timeout to transition to HALF-OPEN
	time.Sleep(settings.Timeout + 50*time.Millisecond)

	if cb.State() != gobreaker.StateHalfOpen {
		t.Fatalf("Expected circuit to be HALF-OPEN, got %s", cb.State().String())
	}

	// Send a failing request in HALF-OPEN state
	_, err := cb.Execute(nil, func() (interface{}, error) {
		return nil, errors.New("simulated failure in half-open")
	})
	if err == nil {
		t.Fatalf("Expected failure in HALF-OPEN state, got success")
	}

	// The circuit should now be OPEN again
	if cb.State() != gobreaker.StateOpen {
		t.Errorf("Expected circuit to be OPEN again after failing half-open request, got %s", cb.State().String())
	}
}
