package tests

import (
	"testing"

	"github.com/davidphex/event-go-api/internal/database"
)

func TestUserModel_CreateAndRetrieve(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	userModel := database.UserModel{DB: db}

	// Test creating a user
	user := createTestUser(t, userModel, "john@example.com", "John Doe")

	if user.Id == 0 {
		t.Error("Expected user ID to be set after creation")
	}

	// Test retrieving the user
	retrievedUser, err := userModel.GetById(user.Id)
	if err != nil {
		t.Fatalf("Failed to retrieve user: %v", err)
	}

	if retrievedUser == nil {
		t.Fatal("Expected to find the user")
	}

	if retrievedUser.Email != "john@example.com" {
		t.Errorf("Expected email 'john@example.com', got '%s'", retrievedUser.Email)
	}

	if retrievedUser.Name != "John Doe" {
		t.Errorf("Expected name 'John Doe', got '%s'", retrievedUser.Name)
	}
}

func TestUserModel_GetNonExistent(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	userModel := database.UserModel{DB: db}

	// Test retrieving non-existent user
	user, err := userModel.GetById(999)
	if err != nil {
		t.Fatalf("Unexpected error when getting non-existent user: %v", err)
	}

	if user != nil {
		t.Error("Expected nil for non-existent user")
	}
}
