package test

import (
	"context"
	"testing"

	"1337b04rd/test/mocks"
)

func TestCreateUser(t *testing.T) {
	// Setup
	userService := mocks.NewMockUserService()

	// Test case: successful user creation
	t.Run("Success", func(t *testing.T) {
		user, err := userService.CreateUser(context.Background())
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if user == nil {
			t.Error("Expected user to be created, got nil")
		} else {
			if user.ID == "" {
				t.Error("Expected user ID to be set")
			}
			if user.Name == "" {
				t.Error("Expected user name to be set")
			}
		}
	})

	// Test case: service error
	t.Run("Service Error", func(t *testing.T) {
		userService.MockError = mocks.ErrStorageError
		_, err := userService.CreateUser(context.Background())
		if err != mocks.ErrStorageError {
			t.Errorf("Expected storage error, got %v", err)
		}
	})
}

func TestGetUser(t *testing.T) {
	// Setup
	userService := mocks.NewMockUserService()
	ctx := context.Background()

	// Create a test user
	testUser, _ := userService.CreateUser(ctx)

	// Test case: get existing user
	t.Run("Get Existing User", func(t *testing.T) {
		user, err := userService.GetUser(ctx, testUser.ID)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if user == nil {
			t.Error("Expected user to be found, got nil")
		} else {
			if user.ID != testUser.ID {
				t.Errorf("Expected user ID %s, got %s", testUser.ID, user.ID)
			}
		}
	})

	// Test case: user not found
	t.Run("User Not Found", func(t *testing.T) {
		user, err := userService.GetUser(ctx, "non-existent-id")
		if err != nil {
			t.Errorf("Expected no error for non-existent user, got %v", err)
		}
		if user != nil {
			t.Error("Expected nil for non-existent user")
		}
	})

	// Test case: service error
	t.Run("Service Error", func(t *testing.T) {
		userService.MockError = mocks.ErrStorageError
		_, err := userService.GetUser(ctx, testUser.ID)
		if err != mocks.ErrStorageError {
			t.Errorf("Expected storage error, got %v", err)
		}
	})
}

func TestUpdateUserName(t *testing.T) {
	// Setup
	userService := mocks.NewMockUserService()
	ctx := context.Background()

	// Create a test user
	testUser, _ := userService.CreateUser(ctx)
	newName := "Updated User Name"

	// Test case: successful name update
	t.Run("Success", func(t *testing.T) {
		err := userService.UpdateUserName(ctx, testUser.ID, newName)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// Verify the update
		updatedUser, _ := userService.GetUser(ctx, testUser.ID)
		if updatedUser.Name != newName {
			t.Errorf("Expected user name to be %s, got %s", newName, updatedUser.Name)
		}
	})

	// Test case: non-existent user
	t.Run("Non-existent User", func(t *testing.T) {
		err := userService.UpdateUserName(ctx, "non-existent-id", newName)
		if err != nil {
			t.Errorf("Expected no error for non-existent user, got %v", err)
		}
	})

	// Test case: service error
	t.Run("Service Error", func(t *testing.T) {
		userService.MockError = mocks.ErrStorageError
		err := userService.UpdateUserName(ctx, testUser.ID, newName)
		if err != mocks.ErrStorageError {
			t.Errorf("Expected storage error, got %v", err)
		}
	})
}
