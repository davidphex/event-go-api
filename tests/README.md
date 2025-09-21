# Tests

This directory contains automated tests for the Event Go API.

## Structure

- `helpers.go` - Common test utilities and database setup
- `user_test.go` - Tests for user model operations
- `event_test.go` - Tests for event model operations  
- `attendee_test.go` - Tests for attendee model operations

## Running Tests

### All Tests
```bash
make test
```

### Unit Tests Only
```bash
make test-unit
```

### Specific Model Tests
```bash
make test-user      # User model tests
make test-event     # Event model tests
make test-attendee  # Attendee model tests
```

### Coverage Report
```bash
make test-coverage
```
This generates an HTML coverage report at `coverage.html`.

### Test with Race Detection
```bash
make test-verbose
```

## Test Database

Tests use an in-memory SQLite database that is created fresh for each test. This ensures:
- Tests are isolated and don't affect each other
- No cleanup required
- Fast test execution
- No external dependencies

## What's Tested

### User Model
- Creating users
- Retrieving users by ID
- Handling non-existent users

### Event Model
- Creating events
- Retrieving events by ID
- Getting all events
- Updating events
- Deleting events

### Attendee Model
- Adding attendees to events
- Finding attendees by event and user
- Getting all attendees for an event
- Removing attendees from events

## Adding New Tests

1. Create test functions following the pattern `TestModelName_Operation`
2. Use the helper functions in `helpers.go` for common setup
3. Always use `setupTestDB()` to get a fresh database
4. Call `defer cleanup()` to clean up resources

Example:
```go
func TestUserModel_NewFeature(t *testing.T) {
    db, cleanup := setupTestDB(t)
    defer cleanup()
    
    userModel := database.UserModel{DB: db}
    
    // Your test code here
}
```