.PHONY: build run clean test fmt vet help

# Build the server binary
build:
	@echo "Building server..."
	@go build -o bin/server cmd/server/main.go
	@echo "Build complete: bin/server"

# Run the server without building
run:
	@go run cmd/server/main.go

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@echo "Clean complete"

# Run tests
test:
	@go test -v ./...

# Format code
fmt:
	@go fmt ./...

# Run go vet
vet:
	@go vet ./...

# Run all checks (fmt, vet, test)
check: fmt vet test

# Show help
help:
	@echo "Available targets:"
	@echo "  make build  - Build the server binary"
	@echo "  make run    - Run the server without building"
	@echo "  make clean  - Remove build artifacts"
	@echo "  make test   - Run tests"
	@echo "  make fmt    - Format code"
	@echo "  make vet    - Run go vet"
	@echo "  make check  - Run fmt, vet, and test"
	@echo "  make help   - Show this help message"

# Default target
.DEFAULT_GOAL := help
