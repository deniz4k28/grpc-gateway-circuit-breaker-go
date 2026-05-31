# Stage 1: Build the Go application
FROM golang:1.20-alpine AS builder

# Set necessary environment variables
ENV CGO_ENABLED=0 GOOS=linux

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies. Dependencies will be cached if the go.mod and go.sum files are not changed
RUN go mod download

# Copy the source code
COPY . .

# Generate protobufs
RUN apk add --no-cache protobuf
RUN make proto

# Build the gateway application
RUN go build -ldflags "-s -w" -o /go/bin/gateway ./cmd/gateway/main.go

# Stage 2: Create a minimal image
FROM alpine:latest

WORKDIR /app

# Copy the compiled executable from the builder stage
COPY --from=builder /go/bin/gateway /usr/local/bin/gateway

# Expose the port the gateway will listen on
EXPOSE 8080

# Run the gateway
ENTRYPOINT ["/usr/local/bin/gateway"]
