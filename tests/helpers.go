package tests

import (
	"database/sql"
	"testing"

	"github.com/davidphex/event-go-api/internal/database"
	_ "github.com/mattn/go-sqlite3"
)

// setupTestDB creates an in-memory SQLite database for testing
func setupTestDB(t *testing.T) (*sql.DB, func()) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	// Create tables
	createUsersTable := `
		CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT UNIQUE NOT NULL,
			name TEXT NOT NULL,
			password TEXT NOT NULL
		)
	`
	if _, err := db.Exec(createUsersTable); err != nil {
		t.Fatalf("Failed to create users table: %v", err)
	}

	createEventsTable := `
		CREATE TABLE events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			owner_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			description TEXT NOT NULL,
			date DATETIME NOT NULL,
			location TEXT NOT NULL,
			FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE CASCADE
		)
	`
	if _, err := db.Exec(createEventsTable); err != nil {
		t.Fatalf("Failed to create events table: %v", err)
	}

	createAttendeesTable := `
		CREATE TABLE attendees (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			event_id INTEGER NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
			UNIQUE(user_id, event_id)
		)
	`
	if _, err := db.Exec(createAttendeesTable); err != nil {
		t.Fatalf("Failed to create attendees table: %v", err)
	}

	cleanup := func() {
		db.Close()
	}

	return db, cleanup
}

// createTestUser creates a test user in the database
func createTestUser(t *testing.T, userModel database.UserModel, email, name string) *database.User {
	user := &database.User{
		Email:    email,
		Name:     name,
		Password: "hashedpassword123",
	}

	err := userModel.Insert(user)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	return user
}

// createTestEvent creates a test event in the database
func createTestEvent(t *testing.T, eventModel database.EventModel, ownerId int, name string) *database.Event {
	event := &database.Event{
		OwnerId:     ownerId,
		Name:        name,
		Description: "Test description for " + name,
		Date:        "2024-12-25",
		Location:    "Test Location",
	}

	err := eventModel.Insert(event)
	if err != nil {
		t.Fatalf("Failed to create test event: %v", err)
	}

	return event
}
