package service

import (
	"context"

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
	// Empty implementation
	return nil, nil
}

// GetUser gets a user by ID
func (s *UserService) GetUser(ctx context.Context, id string) (*models.User, error) {
	// Empty implementation
	return nil, nil
}

// UpdateUserName updates a user's name
func (s *UserService) UpdateUserName(ctx context.Context, id string, name string) error {
	// Empty implementation
	return nil
}
