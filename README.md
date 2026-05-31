# 🚀 High-Throughput gRPC API Gateway with Circuit Breaker in Go

[![Go Report Card](https://goreportcard.com/badge/github.com/your-org/grpc-gateway-circuit-breaker-go)](https://goreportcard.com/report/github.com/your-org/grpc-gateway-circuit-breaker-go)
[![Go Version](https://img.shields.io/github/go-mod/go-version/your-org/grpc-gateway-circuit-breaker-go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A robust, high-performance gRPC API Gateway built in Go, engineered to provide seamless request routing, load balancing, and enhanced system resilience through an integrated circuit breaker pattern.

## 🌟 Table of Contents

*   [Features](#-features)
*   [Architecture](#-architecture)
*   [Getting Started](#-getting-started)
    *   [Prerequisites](#prerequisites)
    *   [Installation](#installation)
    *   [Running the Example Backend Service](#running-the-example-backend-service)
    *   [Running the Gateway](#running-the-gateway)
*   [Configuration](#-configuration)
*   [Usage](#-usage)
*   [Project Structure](#-project-structure)
*   [Circuit Breaker Details](#-circuit-breaker-details)
*   [Contributing](#-contributing)
*   [License](#-license)

## ✨ Features

*   **High-Throughput gRPC Proxying**: Efficiently forwards gRPC requests to backend services.
*   **Integrated Circuit Breaker**: Utilizes a sophisticated circuit breaker pattern (powered by `sony/gobreaker`) to prevent cascading failures and provide graceful degradation.
*   **Dynamic Backend Configuration**: Easily configure target backend services.
*   **Observability Ready**: Designed with logging and potential for metrics integration.
*   **Lightweight & Performant**: Built with Go's concurrency model, ensuring high performance with minimal overhead.
*   **Extensible Middleware Support**: Future-proof design to easily add custom request/response interceptors.

## 🏛️ Architecture

The gateway acts as an intermediary between gRPC clients and various gRPC backend services. When a client makes a request to the gateway, the gateway determines the appropriate backend service, checks its circuit breaker status, and then forwards the request. If the backend service is experiencing issues, the circuit breaker will trip, preventing further requests from overwhelming the failing service and returning a fallback error to the client.

```
+----------------+       +-------------------+       +--------------------+
| gRPC Client A  | ----> |                   |       | Backend Service 1  |
+----------------+       |                   |       |  (e.g., Greeter)   |
                         |  gRPC API Gateway | ----> +--------------------+
+----------------+       |   (GoLang)        |       | Backend Service 2  |
| gRPC Client B  | ----> |                   |       |  (e.g., Product)   |
+----------------+       | +---------------+ |       +--------------------+
                         | | CircuitBreaker| | ----> ...
                         | +---------------+ |
                         +-------------------+
```

## 🚀 Getting Started

### Prerequisites

*   [Go (1.18 or higher)](https://golang.org/doc/install)
*   [Protocol Buffers Compiler `protoc`](https://grpc.io/docs/protoc-installation/)
*   `protoc-gen-go` and `protoc-gen-go-grpc` plugins:
    ```bash
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
    ```

### Installation

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/your-org/grpc-gateway-circuit-breaker-go.git
    cd grpc-gateway-circuit-breaker-go
    ```

2.  **Generate Protobuf code:**
    ```bash
    make proto
    ```
    This will generate Go files from the `.proto` definitions located in `pkg/proto`.

3.  **Download dependencies:**
    ```bash
    go mod tidy
    ```

### Running the Example Backend Service

The project includes an example `Greeter` backend service that the gateway can proxy to. This service can be configured to simulate delays or failures, which is useful for testing the circuit breaker.

1.  **Start the backend service:**
    ```bash
    go run cmd/backend/greeter_service/main.go
    ```
    By default, it runs on `localhost:50051`. You can configure its behavior using environment variables:
    *   `GREETER_SERVICE_PORT`: Port to listen on (default: `50051`).
    *   `GREETER_SERVICE_FAILURE_RATE`: Probability of failure (0.0 to 1.0, default: `0.0`).
    *   `GREETER_SERVICE_LATENCY_MS`: Artificial latency in milliseconds (default: `0`).

    _Example with failure and latency:_
    ```bash
    GREETER_SERVICE_FAILURE_RATE=0.6 GREETER_SERVICE_LATENCY_MS=200 go run cmd/backend/greeter_service/main.go
    ```

### Running the Gateway

1.  **Start the gateway:**
    ```bash
    go run cmd/gateway/main.go
    ```
    The gateway will start on `localhost:8080` (configurable). It will attempt to connect to the backend `Greeter` service on `localhost:50051`.

    You can configure the gateway using environment variables:
    *   `GATEWAY_PORT`: Port the gateway listens on (default: `8080`).
    *   `GREETER_BACKEND_ADDR`: Address of the Greeter backend service (default: `localhost:50051`).
    *   `CB_MIN_REQUESTS`: Minimum number of requests before the circuit breaker starts evaluating failure rates.
    *   `CB_FAILURE_THRESHOLD`: If `FailureRatio` exceeds this threshold, the circuit opens (0.0 to 1.0).
    *   `CB_TIMEOUT_MS`: How long (in milliseconds) the circuit stays in the `OPEN` state before transitioning to `HALF-OPEN`.
    *   `CB_INTERVAL_MS`: The period (in milliseconds) after which the circuit breaker resets the counts of requests and failures. `0` means counts are reset on state transitions.
    *   `CB_MAX_REQUESTS`: The maximum number of requests allowed in the `HALF-OPEN` state.

## ⚙️ Configuration

The gateway's behavior can be customized via environment variables.

| Environment Variable         | Default Value     | Description                                                                                             |
| :--------------------------- | :---------------- | :------------------------------------------------------------------------------------------------------ |
| `GATEWAY_PORT`               | `8080`            | The port on which the gRPC gateway will listen.                                                         |
| `GREETER_BACKEND_ADDR`       | `localhost:50051` | The address (host:port) of the Greeter backend service.
| `CB_MIN_REQUESTS`            | `5`               | `gobreaker` option: minimum number of requests to check for failure rate before opening the circuit.    |
| `CB_FAILURE_THRESHOLD`       | `0.6`             | If `FailureRatio` exceeds this threshold (0.0 to 1.0), the circuit opens from `CLOSED` state.         |
| `CB_TIMEOUT_MS`              | `5000`            | `gobreaker` option: how long (in milliseconds) the circuit stays in the `OPEN` state.                   |
| `CB_INTERVAL_MS`             | `0`               | `gobreaker` option: the period (in milliseconds) after which the circuit breaker resets the counts of requests and failures. `0` means counts are reset on state transitions. |
| `CB_MAX_REQUESTS`            | `1`               | `gobreaker` option: the maximum number of requests allowed in the `HALF-OPEN` state.                    |

## 💡 Usage

Once the gateway and backend services are running, you can interact with the gateway using any gRPC client.

**Example Go Client:**

Create a file `client/main.go`:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "grpc-gateway-circuit-breaker-go/pkg/proto" // Adjust module path if needed

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	gatewayAddr := "localhost:8080" // Gateway address

	conn, err := grpc.Dial(gatewayAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := pb.NewGreeterClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	for i := 0; i < 20; i++ { // Make multiple requests to observe circuit breaker behavior
		r, err := c.SayHello(ctx, &pb.HelloRequest{Name: fmt.Sprintf("world-%d", i)})
		if err != nil {
			log.Printf("could not greet: %v", err)
		} else {
			log.Printf("Greeting: %s", r.GetMessage())
		}
		time.Sleep(200 * time.Millisecond) // Add a slight delay between requests
	}
}
```

To run the client:
```bash
go run client/main.go
```

Observe the gateway logs and client output to see the circuit breaker in action as the backend service starts failing.

## 📁 Project Structure

```
.
├── cmd/                          # Main application entry points
│   ├── gateway/
│   │   └── main.go               # Gateway server initialization
│   └── backend/                  # Example backend service entry points
│       └── greeter_service/
│           └── main.go           # Greeter backend service main
├── pkg/                          # Publicly usable packages
│   ├── config/
│   │   └── config.go             # Configuration loading and parsing
│   ├── proto/
│   │   ├── greeter.proto         # Protobuf definitions
│   │   ├── greeter.pb.go         # Generated protobuf structs (after `make proto`)
│   │   └── greeter_grpc.pb.go    # Generated gRPC service interface (after `make proto`)
│   ├── circuitbreaker/
│   │   └── circuitbreaker.go     # Circuit Breaker implementation/wrapper
│   └── gateway/
│       └── gateway.go            # Core gRPC proxying logic
├── internal/                     # Private application-specific packages
│   ├── service/
│   │   └── greeter_service.go    # Implementation of the Greeter gRPC service
│   ├── middleware/
│   │   ├── logging.go            # gRPC server interceptor for logging
│   │   └── recovery.go           # gRPC server interceptor for panic recovery
├── tests/                        # Unit and integration tests
│   ├── gateway_test.go
│   └── circuitbreaker_test.go
├── Dockerfile                    # Docker build file for the gateway
├── Makefile                      # Automation tasks (proto generation, build, run)
├── go.mod                        # Go module definition
├── go.sum                        # Go module checksums
├── README.md                     # Project documentation
└── LICENSE                       # Project license (MIT)
```

## 🛡️ Circuit Breaker Details

This gateway integrates `sony/gobreaker` to provide a robust circuit breaker implementation. Each backend service that the gateway interacts with can have its own circuit breaker instance, managing its health independently.

The circuit breaker operates in three states:

*   **Closed**: Requests are allowed to pass through to the backend service. If a configurable number of consecutive failures occur or the failure rate exceeds a threshold, the circuit transitions to **Open**.
*   **Open**: All requests are immediately rejected without calling the backend service, preventing further load on a failing system. After a configurable timeout, it transitions to **Half-Open**.
*   **Half-Open**: A limited number of test requests are allowed to pass through. If these requests are successful, the circuit transitions back to **Closed**. If they fail, it immediately returns to **Open**.

This mechanism gracefully handles backend service failures, protecting both the client and the failing service from cascading issues.

## 🤝 Contributing

We welcome contributions! Please see our [CONTRIBUTING.md](CONTRIBUTING.md) (not created for this task, but good to mention) for guidelines on how to submit pull requests, report bugs, and suggest features.

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---