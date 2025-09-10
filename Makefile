# 1337b04rd - Anonymous Imageboard Makefile

.PHONY: help build run test clean docker-up docker-down docker-logs docker-restart install-deps coverage fmt lint

# Default target
help: ## Show this help message
	@echo "1337b04rd - Anonymous Imageboard"
	@echo ""
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development targets
build: ## Build the Go binary
	@echo "Building 1337b04rd..."
	go build -o 1337b04rd ./cmd/1337b04rd
	@echo "Build complete: ./1337b04rd"

run: build ## Build and run the application
	@echo "Starting 1337b04rd..."
	./1337b04rd --port 8080

install-deps: ## Install Go dependencies
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Testing targets
test: ## Run all tests
	@echo "Running tests..."
	go test ./...

test-verbose: ## Run tests with verbose output
	@echo "Running tests (verbose)..."
	go test -v ./...

test-race: ## Run tests with race detection
	@echo "Running tests with race detection..."
	go test -race ./...

coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"
	@echo "Coverage summary:"
	@go tool cover -func=coverage.out | tail -1

# Code quality targets
fmt: ## Format Go code
	@echo "Formatting code..."
	go fmt ./...
	gofmt -s -w .

lint: ## Run golint (requires golint to be installed)
	@echo "Running linter..."
	@golint ./... || echo "golint not installed. Install with: go install golang.org/x/lint/golint@latest"

vet: ## Run go vet
	@echo "Running go vet..."
	go vet ./...

check: fmt vet test ## Run format, vet, and tests

# Docker targets
docker-up: ## Start all Docker services
	@echo "Starting Docker services..."
	docker compose up -d
	@echo "Services started. App available at: http://localhost:8080"
	@echo "MinIO console available at: http://localhost:9001"

docker-down: ## Stop all Docker services
	@echo "Stopping Docker services..."
	docker compose down

docker-logs: ## Show Docker logs
	docker compose logs -f

docker-restart: ## Restart all Docker services
	@echo "Restarting Docker services..."
	docker compose down
	docker compose up -d

docker-build: ## Build Docker images
	@echo "Building Docker images..."
	docker compose build

# Cleanup targets
clean: ## Clean build artifacts
	@echo "Cleaning up..."
	rm -f 1337b04rd
	rm -f coverage.out coverage.html
	go clean

clean-all: clean docker-down ## Clean everything including Docker volumes
	@echo "Cleaning Docker volumes..."
	docker compose down -v
	docker system prune -f

# Development workflow
dev: docker-up ## Start development environment
	@echo "Development environment ready!"
	@echo "1. App: http://localhost:8080"
	@echo "2. MinIO: http://localhost:9001 (admin/minioadmin)"
	@echo "3. Run 'make build && make run' to start the app"

# Production build
prod-build: ## Build for production
	@echo "Building for production..."
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o 1337b04rd ./cmd/1337b04rd
	@echo "Production build complete"

# Quick commands
stop: docker-down ## Stop all services
logs: docker-logs ## Show logs
restart: docker-restart ## Restart services
