# LeadTrackerPro Makefile

.PHONY: help start dev build clean test run-sample install deps

# Default target
help:
	@echo "LeadTrackerPro - Available Commands:"
	@echo ""
	@echo "  make start        - Start the application server"
	@echo "  make dev          - Start in development mode (same as start)"
	@echo "  make build        - Build the application binary"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make test         - Run tests"
	@echo "  make install      - Install dependencies"
	@echo "  make run-sample   - Generate and load sample data"
	@echo ""

# Start the server
start:
	@echo "Starting LeadTrackerPro server..."
	@echo "Server will be available at: http://localhost:8083"
	@go run cmd/server/main.go

# Development mode (with auto-reload would require additional tools)
dev: start

# Build the application
build:
	@echo "Building LeadTrackerPro..."
	@go build -o bin/leadtrackerpro.exe cmd/server/main.go
	@echo "Build complete! Binary: bin/leadtrackerpro.exe"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@echo "Clean complete!"

# Run tests
test:
	@echo "Running tests..."
	@go test ./...

# Install dependencies
install: deps

deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies installed!"

# Generate sample data
run-sample:
	@echo "Generating sample data..."
	@go run scripts/generate_real_data.go
	@echo "Sample data generated!"
