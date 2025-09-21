package tests

import (
	"testing"

	"github.com/davidphex/event-go-api/internal/database"
)

func TestEventModel_CreateAndRetrieve(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	userModel := database.UserModel{DB: db}
	eventModel := database.EventModel{DB: db}

	// Create a test user first
	user := createTestUser(t, userModel, "owner@example.com", "Event Owner")

	// Test creating an event
	event := createTestEvent(t, eventModel, user.Id, "Test Conference")

	if event.Id == 0 {
		t.Error("Expected event ID to be set after creation")
	}

	// Test retrieving the event
	retrievedEvent, err := eventModel.Get(event.Id)
	if err != nil {
		t.Fatalf("Failed to retrieve event: %v", err)
	}

	if retrievedEvent == nil {
		t.Fatal("Expected to find the event")
	}

	if retrievedEvent.Name != "Test Conference" {
		t.Errorf("Expected name 'Test Conference', got '%s'", retrievedEvent.Name)
	}

	if retrievedEvent.OwnerId != user.Id {
		t.Errorf("Expected owner ID %d, got %d", user.Id, retrievedEvent.OwnerId)
	}
}

func TestEventModel_GetAll(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	userModel := database.UserModel{DB: db}
	eventModel := database.EventModel{DB: db}

	// Create a test user
	user := createTestUser(t, userModel, "owner@example.com", "Event Owner")

	// Create multiple events
	createTestEvent(t, eventModel, user.Id, "Event 1")
	createTestEvent(t, eventModel, user.Id, "Event 2")
	createTestEvent(t, eventModel, user.Id, "Event 3")

	// Test getting all events
	events, err := eventModel.GetAll()
	if err != nil {
		t.Fatalf("Failed to get all events: %v", err)
	}

	if len(events) != 3 {
		t.Errorf("Expected 3 events, got %d", len(events))
	}
}

func TestEventModel_Update(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	userModel := database.UserModel{DB: db}
	eventModel := database.EventModel{DB: db}

	// Create a test user and event
	user := createTestUser(t, userModel, "owner@example.com", "Event Owner")
	event := createTestEvent(t, eventModel, user.Id, "Original Event")

	// Update the event
	event.Name = "Updated Event"
	event.Description = "Updated description"
	event.Location = "Updated location"

	err := eventModel.Update(event)
	if err != nil {
		t.Fatalf("Failed to update event: %v", err)
	}

	// Verify the update
	updatedEvent, err := eventModel.Get(event.Id)
	if err != nil {
		t.Fatalf("Failed to retrieve updated event: %v", err)
	}

	if updatedEvent.Name != "Updated Event" {
		t.Errorf("Expected name 'Updated Event', got '%s'", updatedEvent.Name)
	}

	if updatedEvent.Description != "Updated description" {
		t.Errorf("Expected description 'Updated description', got '%s'", updatedEvent.Description)
	}
}

func TestEventModel_Delete(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	userModel := database.UserModel{DB: db}
	eventModel := database.EventModel{DB: db}

	// Create a test user and event
	user := createTestUser(t, userModel, "owner@example.com", "Event Owner")
	event := createTestEvent(t, eventModel, user.Id, "Event to Delete")

	// Delete the event
	err := eventModel.Delete(event.Id)
	if err != nil {
		t.Fatalf("Failed to delete event: %v", err)
	}

	// Verify the event is deleted
	deletedEvent, err := eventModel.Get(event.Id)
	if err != nil {
		t.Fatalf("Unexpected error when getting deleted event: %v", err)
	}

	if deletedEvent != nil {
		t.Error("Expected event to be deleted")
	}
}
