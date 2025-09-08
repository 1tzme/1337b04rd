package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"1337b04rd/internal/core/models"
	"1337b04rd/internal/port"
)

// UserService implements the ports.UserService interface
type UserService struct {
	repo      port.Repository
	apiClient port.APIClient
}

// NewUserService creates a new UserService
func NewUserService(repo port.Repository, apiClient port.APIClient) *UserService {
	return &UserService{
		repo:      repo,
		apiClient: apiClient,
	}
}

// CreateUser creates a new user with a random Rick and Morty avatar and name
func (s *UserService) CreateUser(ctx context.Context) (*models.User, error) {
	// Generate a random character ID between 1 and 20
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	characterID := r.Intn(20) + 1
	
	// Get character from Rick and Morty API
	character, err := s.apiClient.GetCharacter(ctx, characterID)
	if err != nil {
		// Fallback to default user if API call fails
		defaultUser := &models.User{
			ID:     fmt.Sprintf("user-%d", time.Now().UnixNano()),
			Name:   "Anonymous",
			Avatar: "",
		}
		return defaultUser, nil
	}
	
	// Create new user with character data
	user := &models.User{
		ID:     fmt.Sprintf("user-%d", time.Now().UnixNano()),
		Name:   character["name"].(string),
		Avatar: character["image"].(string),
	}
	
	// Save user to database
	err = s.repo.CreateUser(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	
	return user, nil
}

// GetUser gets a user by ID
func (s *UserService) GetUser(ctx context.Context, id string) (*models.User, error) {
	// Get user from database
	user, err := s.repo.GetUser(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	if user == nil {
		return nil, fmt.Errorf("user not found with ID: %s", id)
	}
	
	return user, nil
}

// UpdateUserName updates a user's name
func (s *UserService) UpdateUserName(ctx context.Context, id string, name string) error {
	// Get existing user
	user, err := s.repo.GetUser(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}
	
	if user == nil {
		return fmt.Errorf("user not found with ID: %s", id)
	}
	
	// Update name
	user.Name = name
	
	// Save updated user
	err = s.repo.UpdateUser(ctx, user)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	
	return nil
}
