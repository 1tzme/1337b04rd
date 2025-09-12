package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"1337b04rd/internal/core/models"
	"1337b04rd/internal/port"
)

// SessionService implements the ports.SessionService interface
type SessionService struct {
	repo        port.Repository
	userService port.UserService
}

// NewSessionService creates a new SessionService
func NewSessionService(repo port.Repository, userService port.UserService) *SessionService {
	return &SessionService{
		repo:        repo,
		userService: userService,
	}
}

// CreateSession creates a new session
func (s *SessionService) CreateSession(ctx context.Context, userID string) (*models.Session, error) {
	// Get user data
	user, err := s.userService.GetUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user for session: %w", err)
	}
	
	sessionID, err := s.generateID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session ID: %w", err)
	}
	session := &models.Session{
		ID:        sessionID,
		UserID:    user.ID,
		UserName:  user.Name,
		Avatar:    user.Avatar,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour), // 30 days
	}
	
	// Save session to database
	err = s.repo.CreateSession(ctx, session)
	if err != nil {
		return nil, fmt.Errorf("failed to create session in database: %w", err)
	}
	
	return session, nil
}

// GetSession gets a session by ID
func (s *SessionService) GetSession(ctx context.Context, id string) (*models.Session, error) {
	// Get session from database
	session, err := s.repo.GetSession(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}
	
	if session == nil {
		return nil, nil
	}
	
	// Check if session is expired
	if time.Now().After(session.ExpiresAt) {
		// Delete expired session
		_ = s.repo.DeleteSession(ctx, id)
		return nil, nil
	}
	
	return session, nil
}

// DeleteSession deletes a session
func (s *SessionService) DeleteSession(ctx context.Context, id string) error {
	return s.repo.DeleteSession(ctx, id)
}

func (s *SessionService) generateID() (string, error) {
		bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
