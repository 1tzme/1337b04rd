package service

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"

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
	userID, err := s.generateID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate post ID: %w", err)
	}

	characterID, err := generateRandomInt(1, 826)
	if err != nil {
		return nil, fmt.Errorf("failed to generate random character ID: %w", err)
	}

	characterData, err := s.apiClient.GetCharacter(ctx, characterID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch character data: %w", err)
	}

	name, ok := characterData["name"].(string)
	if !ok {
		name = fmt.Sprintf("Anonymous_%d", characterID)
	}

	avatar, ok := characterData["image"].(string)
	if !ok {
		avatar = ""
	}

	user := &models.User{
		ID:       userID,
		Name:     name,
		Avatar:   avatar,
		Sessions: []models.Session{},
	}

	err = s.repo.CreateUser(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetUser gets a user by ID
func (s *UserService) GetUser(ctx context.Context, id string) (*models.User, error) {
	if id == "" {
		return nil, fmt.Errorf("userID cannot be empty")
	}

	user, err := s.repo.GetUser(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// UpdateUserName updates a user's name
func (s *UserService) UpdateUserName(ctx context.Context, id string, name string) error {
	if id == "" {
		return fmt.Errorf("user ID cannot be empty")
	}

	if name == "" {
		return fmt.Errorf("user name cannot be empty")
	}

	existingUser, err := s.repo.GetUser(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get user for update: %w", err)
	}

	existingUser.Name = name
	err = s.repo.UpdateUser(ctx, existingUser)
	if err != nil {
		return fmt.Errorf("failed to update user name: %w", err)
	}

	return nil
}

// Helper methods

// generateID generates unique ID
func (s *UserService) generateID() (string, error) {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// generateRandomIntInRange generates random number in range [min, max]
func generateRandomInt(min, max int) (int, error) {
	bytes := make([]byte, 4)
	_, err := rand.Read(bytes)
	if err != nil {
		return 0, err
	}

	randomInt := int(binary.BigEndian.Uint32(bytes))

	rangeSize := max - min + 1
	randomInt = (randomInt % rangeSize) + min
	return randomInt, nil
}
