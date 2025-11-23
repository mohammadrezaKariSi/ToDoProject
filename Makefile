.PHONY: help run build test benchmark clean stop logs migrate

# Default target
help:
	@echo "Available targets:"
	@echo "  make run        - Start the project with docker compose"
	@echo "  make build      - Build the Go application"
	@echo "  make test       - Run unit tests"
	@echo "  make benchmark  - Run performance benchmarks"
	@echo "  make migrate    - Run database migrations"
	@echo "  make stop       - Stop all docker containers"
	@echo "  make clean      - Clean up containers and volumes"
	@echo "  make logs       - Show application logs"

# Start the project
run:
	@echo "Starting the project..."
	docker compose up --build -d
	@echo "Project started successfully!"
	@echo "API is available at http://localhost:8080"
	@echo "Run 'make logs' to view logs"

# Build the Go application locally
build:
	@echo "Building the application..."
	go build -o bin/todoapp ./cmd
	@echo "Build complete: bin/todoapp"

# Run unit tests
test:
	@echo "Running unit tests..."
	go test -v -race -coverprofile=coverage.out ./...
	@echo "Test coverage:"
	go tool cover -func=coverage.out

# Run benchmarks
benchmark:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem -run=^$$ ./...

# Run database migrations manually
migrate:
	@echo "Running migrations..."
	docker compose up migrations
	@echo "Migrations completed!"

# Stop containers
stop:
	@echo "Stopping containers..."
	docker compose stop

# Clean up everything
clean:
	@echo "Cleaning up containers and volumes..."
	docker compose down -v
	rm -f coverage.out
	rm -rf bin/
	@echo "Cleanup complete!"

# Show logs
logs:
	docker compose logs -f app

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy
	@echo "Dependencies installed!"

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "Code formatted!"

# Run linter
lint:
	@echo "Running linter..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed. Install it from https://golangci-lint.run/usage/install/"; \
	fi

