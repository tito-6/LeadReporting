# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy dependency definitions
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN go build -o main ./cmd/server/main.go

# Run stage
FROM alpine:latest

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/main .

# Copy web assets
COPY --from=builder /app/web ./web

# Create a directory for persistent data
RUN mkdir -p /app/data

# Expose the application port
EXPOSE 8083

# Run the application
CMD ["./main"]
