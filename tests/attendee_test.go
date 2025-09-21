package tests

import (
	"testing"

	"github.com/davidphex/event-go-api/internal/database"
)

func TestAttendeeModel_AddAttendee(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	userModel := database.UserModel{DB: db}
	eventModel := database.EventModel{DB: db}
	attendeeModel := database.AttendeeModel{DB: db}

	// Create test data
	owner := createTestUser(t, userModel, "owner@example.com", "Event Owner")
	attendee := createTestUser(t, userModel, "attendee@example.com", "Event Attendee")
	event := createTestEvent(t, eventModel, owner.Id, "Test Event")

	// Add attendee to event
	attendeeRecord := &database.Attendee{
		UserId:  attendee.Id,
		EventId: event.Id,
	}

	result, err := attendeeModel.Insert(attendeeRecord)
	if err != nil {
		t.Fatalf("Failed to add attendee: %v", err)
	}

	if result.Id == 0 {
		t.Error("Expected attendee ID to be set")
	}

	if result.UserId != attendee.Id {
		t.Errorf("Expected user ID %d, got %d", attendee.Id, result.UserId)
	}

	if result.EventId != event.Id {
		t.Errorf("Expected event ID %d, got %d", event.Id, result.EventId)
	}
}

func TestAttendeeModel_GetByEventAndAttendee(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	userModel := database.UserModel{DB: db}
	eventModel := database.EventModel{DB: db}
	attendeeModel := database.AttendeeModel{DB: db}

	// Create test data
	owner := createTestUser(t, userModel, "owner@example.com", "Event Owner")
	attendee := createTestUser(t, userModel, "attendee@example.com", "Event Attendee")
	event := createTestEvent(t, eventModel, owner.Id, "Test Event")

	// Add attendee to event
	attendeeRecord := &database.Attendee{
		UserId:  attendee.Id,
		EventId: event.Id,
	}
	attendeeModel.Insert(attendeeRecord)

	// Test retrieving the attendee
	foundAttendee, err := attendeeModel.GetByEventAndAttendee(event.Id, attendee.Id)
	if err != nil {
		t.Fatalf("Failed to get attendee: %v", err)
	}

	if foundAttendee == nil {
		t.Fatal("Expected to find attendee")
	}

	if foundAttendee.UserId != attendee.Id {
		t.Errorf("Expected user ID %d, got %d", attendee.Id, foundAttendee.UserId)
	}

	// Test non-existent attendee
	nonExistent, err := attendeeModel.GetByEventAndAttendee(999, 999)
	if err != nil {
		t.Fatalf("Unexpected error for non-existent attendee: %v", err)
	}

	if nonExistent != nil {
		t.Error("Expected nil for non-existent attendee")
	}
}

func TestAttendeeModel_GetAttendeesByEvent(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	userModel := database.UserModel{DB: db}
	eventModel := database.EventModel{DB: db}
	attendeeModel := database.AttendeeModel{DB: db}

	// Create test data
	owner := createTestUser(t, userModel, "owner@example.com", "Event Owner")
	attendee1 := createTestUser(t, userModel, "attendee1@example.com", "Attendee 1")
	attendee2 := createTestUser(t, userModel, "attendee2@example.com", "Attendee 2")
	event := createTestEvent(t, eventModel, owner.Id, "Test Event")

	// Add multiple attendees to event
	attendeeRecord1 := &database.Attendee{UserId: attendee1.Id, EventId: event.Id}
	attendeeRecord2 := &database.Attendee{UserId: attendee2.Id, EventId: event.Id}

	attendeeModel.Insert(attendeeRecord1)
	attendeeModel.Insert(attendeeRecord2)

	// Test getting all attendees for the event
	attendees, err := attendeeModel.GetAttendeesByEvent(event.Id)
	if err != nil {
		t.Fatalf("Failed to get attendees: %v", err)
	}

	if len(attendees) != 2 {
		t.Errorf("Expected 2 attendees, got %d", len(attendees))
	}
}

func TestAttendeeModel_RemoveAttendee(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	userModel := database.UserModel{DB: db}
	eventModel := database.EventModel{DB: db}
	attendeeModel := database.AttendeeModel{DB: db}

	// Create test data
	owner := createTestUser(t, userModel, "owner@example.com", "Event Owner")
	attendee := createTestUser(t, userModel, "attendee@example.com", "Event Attendee")
	event := createTestEvent(t, eventModel, owner.Id, "Test Event")

	// Add attendee to event
	attendeeRecord := &database.Attendee{
		UserId:  attendee.Id,
		EventId: event.Id,
	}
	attendeeModel.Insert(attendeeRecord)

	// Verify attendee exists
	foundAttendee, _ := attendeeModel.GetByEventAndAttendee(event.Id, attendee.Id)
	if foundAttendee == nil {
		t.Fatal("Attendee should exist before deletion")
	}

	// Remove attendee
	err := attendeeModel.Delete(attendee.Id, event.Id)
	if err != nil {
		t.Fatalf("Failed to remove attendee: %v", err)
	}

	// Verify attendee is removed
	removedAttendee, err := attendeeModel.GetByEventAndAttendee(event.Id, attendee.Id)
	if err != nil {
		t.Fatalf("Unexpected error checking removed attendee: %v", err)
	}

	if removedAttendee != nil {
		t.Error("Expected attendee to be removed")
	}
}
