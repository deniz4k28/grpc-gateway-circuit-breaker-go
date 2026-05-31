.PHONY: proto build run-gateway run-backend test clean

# Default Go version
GO_VERSION ?= 1.20

# Define paths
PROTOS_DIR := pkg/proto
GATEWAY_CMD := cmd/gateway
BACKEND_CMD := cmd/backend/greeter_service

# Protobuf generation
proto:
	@echo "Generating protobuf Go files..."
	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		$(PROTOS_DIR)/greeter.proto

# Build the gateway
build-gateway: proto
	@echo "Building gateway..."
	go build -o bin/gateway $(GATEWAY_CMD)/main.go

# Build the backend service
build-backend: proto
	@echo "Building backend service..."
	go build -o bin/greeter_service $(BACKEND_CMD)/main.go

# Run the gateway
run-gateway: build-gateway
	@echo "Running gateway..."
	./bin/gateway

# Run the backend service
run-backend: build-backend
	@echo "Running backend service..."
	./bin/greeter_service

# Run all tests
test:
	@echo "Running tests..."
	go test ./...

# Clean generated files and binaries
clean:
	@echo "Cleaning up..."
	rm -f $(PROTOS_DIR)/*.pb.go
	rm -rf bin/
	go clean -modcache
