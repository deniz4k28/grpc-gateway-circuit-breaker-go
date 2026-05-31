package circuitbreaker

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/sony/gobreaker"
)

// CircuitBreaker represents a wrapper around sony/gobreaker.CircuitBreaker.
type CircuitBreaker struct {
	cb *gobreaker.CircuitBreaker
	logger *log.Logger
}

// Settings defines the configuration for a circuit breaker instance.
type Settings struct {
	Name             string
	MaxRequests      uint32        // MaxRequests in HALF-OPEN state
	Interval         time.Duration // Interval to clear counts
	Timeout          time.Duration // Time to wait in OPEN state
	MinRequests      uint32        // MinRequests to enable checking failure rate
	FailureThreshold float64       // Custom failure rate threshold (0.0 to 1.0)
}

// NewCircuitBreaker creates and returns a new CircuitBreaker instance.
func NewCircuitBreaker(settings Settings, logger *log.Logger) *CircuitBreaker {
	if logger == nil {
		logger = log.Default()
	}

	cbSettings := gobreaker.Settings{
		Name:        settings.Name,
		MaxRequests: settings.MaxRequests,
		Interval:    settings.Interval,
		Timeout:     settings.Timeout,
		ReadyToOpen: func(counts gobreaker.Counts) bool {
			// Only consider opening the circuit if we have enough requests
			// and the failure rate exceeds the defined threshold.
			if counts.Request == 0 {
				return false
			}
			failureRatio := float64(counts.TotalFailures) / float64(counts.Request)
			shouldOpen := counts.Request >= settings.MinRequests && failureRatio >= settings.FailureThreshold
			if shouldOpen {
				logger.Printf("Circuit Breaker '%s' transitioning to OPEN: Requests=%d, Failures=%d, FailureRatio=%.2f >= Threshold=%.2f",
					settings.Name, counts.Request, counts.TotalFailures, failureRatio, settings.FailureThreshold)
			}
			return shouldOpen
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			logger.Printf("Circuit Breaker '%s' state changed from %s to %s", name, from.String(), to.String())
		},
	}

	return &CircuitBreaker{
		cb:     gobreaker.NewTwoStepCircuitBreaker(cbSettings),
		logger: logger,
	}
}

// Execute wraps a function call with the circuit breaker logic.
// It returns the result of the function or an error if the circuit is open
// or if the wrapped function call fails.
func (cb *CircuitBreaker) Execute(req interface{}, fn func() (interface{}, error)) (interface{}, error) {
	// TwoStepCircuitBreaker requires `Allow()` and `Do()` in two steps.
	// For gRPC proxy, we can perform Allow() and then call the backend.
	// If backend fails, report failure. If successful, report success.
	done, err := cb.cb.Allow()
	if err != nil {
		// Circuit is open or half-open and not allowing requests.
		// Return an error indicating the circuit is open.
		cb.logger.Printf("Circuit Breaker '%s' prevented request. Current state: %s", cb.cb.Name(), cb.cb.State().String())
		return nil, fmt.Errorf("circuit breaker is open for %s: %w", cb.cb.Name(), err)
	}

	result, funcErr := fn()
	if funcErr != nil {
		done(false) // Report failure
		return nil, funcErr
	}
	done(true) // Report success
	return result, nil
}

// IsOpen checks if the circuit breaker is in an OPEN state.
func (cb *CircuitBreaker) IsOpen() bool {
	return cb.cb.State() == gobreaker.StateOpen
}

// State returns the current state of the circuit breaker.
func (cb *CircuitBreaker) State() gobreaker.State {
	return cb.cb.State()
}

// ErrCircuitOpen is returned when the circuit breaker is open.
var ErrCircuitOpen = errors.New("circuit breaker is open")
