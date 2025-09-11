package service

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"log/slog"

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
	slog.Info("Creating new user")

	userID, err := s.generateID()
	if err != nil {
		slog.Error("Failed to generate user ID", slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to generate user ID: %w", err)
	}

	characterID, err := generateRandomInt(1, 826)
	if err != nil {
		slog.Error("Failed to generate random character ID", slog.String("userID", userID), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to generate random character ID: %w", err)
	}

	slog.Info("Fetching character", slog.Int("characterID", characterID), slog.String("userID", userID))
	characterData, err := s.apiClient.GetCharacter(ctx, characterID)
	if err != nil {
		slog.Error("Failed to fetch character from API", slog.Int("characterID", characterID), slog.String("userID", userID), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to fetch character data: %w", err)
	}

	name, ok := characterData["name"].(string)
	if !ok {
		slog.Warn("Character name not found or invalid", slog.Int("characterID", characterID))
		name = fmt.Sprintf("Anonymous_%d", characterID)
	}

	avatar, ok := characterData["image"].(string)
	if !ok {
		slog.Warn("Character avatar not found or invalid", slog.Int("characterID", characterID))
		avatar = ""
	}

	slog.Info("Character data extracted", slog.Int("characterID", characterID), slog.String("name", name), slog.String("avatar", avatar))
	user := &models.User{
		ID:       userID,
		Name:     name,
		Avatar:   avatar,
		Sessions: []models.Session{},
	}

	if err = s.repo.CreateUser(ctx, user); err != nil {
		slog.Error("Failed to create user in repository", slog.String("userID", userID), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	slog.Info("User created successfully", slog.String("userID", userID), slog.Int("characterID", characterID))
	return user, nil
}

// GetUser gets a user by ID
func (s *UserService) GetUser(ctx context.Context, id string) (*models.User, error) {
	slog.Info("Getting user by ID", slog.String("userID", id))

	if id == "" {
		slog.Warn("Attempted to get user with empty ID")
		return nil, fmt.Errorf("userID cannot be empty")
	}

	user, err := s.repo.GetUser(ctx, id)
	if err != nil {
		slog.Error("Failed to get user from repository", slog.String("userID", id), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	slog.Info("User retrieved successfully", slog.String("userID", id), slog.String("userName", user.Name))
	return user, nil
}

// UpdateUserName updates a user's name and propagates the change to all posts, comments, and sessions
func (s *UserService) UpdateUserName(ctx context.Context, id string, name string) error {
	slog.Info("Updating user name", slog.String("userID", id), slog.String("newName", name))

	if id == "" {
		slog.Warn("Attempted to update user name with empty ID")
		return fmt.Errorf("user ID cannot be empty")
	}

	if name == "" {
		slog.Warn("Attempted to update user name with empty name", slog.String("userID", id))
		return fmt.Errorf("user name cannot be empty")
	}

	existingUser, err := s.repo.GetUser(ctx, id)
	if err != nil {
		slog.Error("Failed to get user from repository", slog.String("userID", id), slog.String("error", err.Error()))
		return fmt.Errorf("failed to get user for update: %w", err)
	}

	oldName := existingUser.Name
	existingUser.Name = name

	// Update user record
	if err := s.repo.UpdateUser(ctx, existingUser); err != nil {
		slog.Error("Failed to update user name in repository", slog.String("oldName", oldName), slog.String("newName", name), slog.String("error", err.Error()))
		return fmt.Errorf("failed to update user name: %w", err)
	}

	// Update posts with the new username
	if err := s.repo.UpdatePostsUserName(ctx, id, name); err != nil {
		slog.Error("Failed to update posts with new username", slog.String("userID", id), slog.String("error", err.Error()))
		return fmt.Errorf("failed to update posts: %w", err)
	}

	// Update comments with the new username
	if err := s.repo.UpdateCommentsUserName(ctx, id, name); err != nil {
		slog.Error("Failed to update comments with new username", slog.String("userID", id), slog.String("error", err.Error()))
		return fmt.Errorf("failed to update comments: %w", err)
	}

	// Update sessions with the new username
	if err := s.repo.UpdateSessionsUserName(ctx, id, name); err != nil {
		slog.Error("Failed to update sessions with new username", slog.String("userID", id), slog.String("error", err.Error()))
		return fmt.Errorf("failed to update sessions: %w", err)
	}

	slog.Info("User name updated successfully across all content",
		slog.String("userID", id),
		slog.String("oldName", oldName),
		slog.String("newName", name))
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
