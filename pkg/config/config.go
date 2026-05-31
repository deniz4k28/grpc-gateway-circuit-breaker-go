package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

// CircuitBreakerConfig holds configuration for the circuit breaker.
type CircuitBreakerConfig struct {
	MinRequests      uint32
	FailureThreshold float64 // Custom threshold for failure rate (0.0 to 1.0)
	IntervalMs       uint32
	TimeoutMs        uint32
	MaxRequests      uint32
}

// Config holds all application-wide configurations.
type Config struct {
	GatewayPort        int
	GreeterBackendAddr string
	CircuitBreaker     CircuitBreakerConfig
}

// LoadConfig loads configuration from environment variables.
func LoadConfig() *Config {
	cfg := &Config{
		GatewayPort:        getEnvAsInt("GATEWAY_PORT", 8080),
		GreeterBackendAddr: getEnv("GREETER_BACKEND_ADDR", "localhost:50051"),
		CircuitBreaker: CircuitBreakerConfig{
			MinRequests:      getEnvAsUint32("CB_MIN_REQUESTS", 5),
			FailureThreshold: getEnvAsFloat64("CB_FAILURE_THRESHOLD", 0.6), // 60% failure threshold
			IntervalMs:       getEnvAsUint32("CB_INTERVAL_MS", 0),          // 0 means reset on state transition
			TimeoutMs:        getEnvAsUint32("CB_TIMEOUT_MS", 5000),         // 5 seconds
			MaxRequests:      getEnvAsUint32("CB_MAX_REQUESTS", 1),          // 1 request in HALF-OPEN state
		},
	}
	return cfg
}

func getEnv(key string, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	strValue := getEnv(key, "")
	if strValue == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(strValue)
	if err != nil {
		log.Printf("Warning: Invalid value for environment variable %s, using default %d. Error: %v", key, defaultValue, err)
		return defaultValue
	}
	return value
}

func getEnvAsUint32(key string, defaultValue uint32) uint32 {
	strValue := getEnv(key, "")
	if strValue == "" {
		return defaultValue
	}
	value, err := strconv.ParseUint(strValue, 10, 32)
	if err != nil {
		log.Printf("Warning: Invalid value for environment variable %s, using default %d. Error: %v", key, defaultValue, err)
		return defaultValue
	}
	return uint32(value)
}

func getEnvAsFloat64(key string, defaultValue float64) float64 {
	strValue := getEnv(key, "")
	if strValue == "" {
		return defaultValue
	}
	value, err := strconv.ParseFloat(strValue, 64)
	if err != nil {
		log.Printf("Warning: Invalid value for environment variable %s, using default %.2f. Error: %v", key, defaultValue, err)
		return defaultValue
	}
	return value
}
