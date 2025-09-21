# Go Event API - Test Commands

.PHONY: test test-unit test-integration test-coverage test-verbose clean

# Run all tests
test:
	go test ./tests/... -v

# Run unit tests only (database models)
test-unit:
	go test ./tests/ -v -run "TestUserModel|TestEventModel|TestAttendeeModel"

# Run integration tests (if you create them later)
test-integration:
	go test ./cmd/api/... -v

# Run tests with coverage
test-coverage:
	go test ./tests/... -v -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests with verbose output and race detection
test-verbose:
	go test ./tests/... -v -race

# Clean test artifacts
clean:
	rm -f coverage.out coverage.html

# Run a specific test
test-user:
	go test ./tests/ -v -run "TestUserModel"

test-event:
	go test ./tests/ -v -run "TestEventModel"

test-attendee:
	go test ./tests/ -v -run "TestAttendeeModel"

# Run tests and watch for changes (requires entr)
test-watch:
	find . -name "*.go" | entr -c make test