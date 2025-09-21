# Go Event API - Development Commands

.PHONY: test test-unit test-integration test-coverage test-verbose clean dev build run deps check-deps lint format help

# Default target
.DEFAULT_GOAL := help

# Development
dev: test run

# Quick development run (test first, then run if tests pass)
run: test
	@echo "🚀 Starting development server..."
	go run ./cmd/api

# Build with testing
build: test
	@echo "🔨 Running tests before building..."
	@echo "✅ Tests passed, building application..."
	go build -o bin/event-api ./cmd/api
	@echo "✅ Build complete: bin/event-api"

# Production build with optimizations
build-prod: test
	@echo "🔨 Running tests before production build..."
	@echo "✅ Tests passed, building optimized production binary..."
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o bin/event-api ./cmd/api
	@echo "✅ Production build complete: bin/event-api"

# Install dependencies
deps:
	@echo "📦 Installing dependencies..."
	go mod download
	go mod tidy

# Check if dependencies are up to date
check-deps:
	@echo "🔍 Checking dependencies..."
	go mod verify
	go list -u -m all

# Format code
format:
	@echo "🎨 Formatting code..."
	go fmt ./...
	go mod tidy

# Generate Swagger documentation
swagger:
	@echo "📚 Generating Swagger documentation..."
	@if command -v swag >/dev/null 2>&1; then \
		swag init --dir ./cmd/api --parseDependency --parseInternal --parseDepth 1; \
	else \
		echo "⚠️  swag not installed. Install with: go install github.com/swaggo/swag/cmd/swag@latest"; \
	fi

# Lint code (requires golangci-lint)
lint:
	@echo "🔍 Linting code..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "⚠️  golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
		go vet ./...; \
	fi

# Pre-commit checks (format, lint, test)
pre-commit: format lint test
	@echo "✅ Pre-commit checks passed"

# CI/CD pipeline simulation
ci: deps format lint test build
	@echo "✅ CI pipeline completed successfully"

# Run all tests
test:
	@echo "🧪 Running tests..."
	go test ./tests/... -v

# Run unit tests only (database models)
test-unit:
	go test ./tests/ -v -run "TestUserModel|TestEventModel|TestAttendeeModel"

# Run integration tests (if you create them later)
test-integration:
	go test ./cmd/api/... -v

# Run tests with coverage
test-coverage:
	@echo "🧪 Running tests with coverage..."
	go test ./tests/... -v -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "📊 Coverage report generated: coverage.html"

# Run tests with verbose output and race detection
test-verbose:
	go test ./tests/... -v -race

# Database migrations (if you have migrate tool)
migrate-up:
	@if command -v migrate >/dev/null 2>&1; then \
		migrate -path ./cmd/migrate/migrations -database "sqlite3://data.db" up; \
	else \
		echo "⚠️  migrate tool not installed. Running Go migration instead..."; \
		go run ./cmd/migrate; \
	fi

migrate-down:
	@if command -v migrate >/dev/null 2>&1; then \
		migrate -path ./cmd/migrate/migrations -database "sqlite3://data.db" down; \
	else \
		echo "⚠️  migrate tool not available"; \
	fi

# Clean build artifacts and test files
clean:
	@echo "🧹 Cleaning up..."
	rm -f coverage.out coverage.html
	rm -rf bin/
	rm -f data.db
	go clean

# Clean and rebuild everything
rebuild: clean build

# Run a specific test
test-user:
	go test ./tests/ -v -run "TestUserModel"

test-event:
	go test ./tests/ -v -run "TestEventModel"

test-attendee:
	go test ./tests/ -v -run "TestAttendeeModel"

# Development with hot reload (requires air: go install github.com/cosmtrek/air@latest)
dev-watch:
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "⚠️  air not installed. Install with: go install github.com/cosmtrek/air@latest"; \
		echo "🔄 Falling back to basic file watching..."; \
		find . -name "*.go" | entr -r go run ./cmd/api; \
	fi

# Run tests and watch for changes (requires entr)
test-watch:
	@if command -v entr >/dev/null 2>&1; then \
		find . -name "*.go" | entr -c make test; \
	else \
		echo "⚠️  entr not installed. Install with your package manager (e.g., brew install entr)"; \
	fi

# Help target
help:
	@echo "🚀 Go Event API - Available Commands:"
	@echo ""
	@echo "Development:"
	@echo "  dev          - Run tests then start development server"
	@echo "  run          - Run tests then start server"
	@echo "  dev-watch    - Start development server with hot reload (requires air)"
	@echo ""
	@echo "Building:"
	@echo "  build        - Run tests then build application"
	@echo "  build-prod   - Run tests then build optimized production binary"
	@echo "  rebuild      - Clean and rebuild everything"
	@echo ""
	@echo "Testing:"
	@echo "  test         - Run all tests"
	@echo "  test-unit    - Run unit tests only"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  test-verbose - Run tests with race detection"
	@echo "  test-watch   - Run tests on file changes (requires entr)"
	@echo "  test-user    - Run user model tests"
	@echo "  test-event   - Run event model tests"
	@echo "  test-attendee - Run attendee model tests"
	@echo ""
	@echo "Code Quality:"
	@echo "  format       - Format code"
	@echo "  swagger      - Generate Swagger documentation"
	@echo "  lint         - Lint code (requires golangci-lint)"
	@echo "  pre-commit   - Run format, lint, and tests"
	@echo ""
	@echo "Database:"
	@echo "  migrate-up   - Run database migrations"
	@echo "  migrate-down - Rollback database migrations"
	@echo ""
	@echo "Utilities:"
	@echo "  deps         - Install dependencies"
	@echo "  check-deps   - Check dependency status"
	@echo "  clean        - Clean build artifacts"
	@echo "  ci           - Run full CI pipeline"
	@echo "  help         - Show this help message"