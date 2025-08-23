package service

import (
	"context"
	"time"

	"1337b04rd/internal/port"
)

// CleanupService implements the ports.CleanupService interface
type CleanupService struct {
	repo        port.Repository
	postService port.PostService
	quitChan    chan struct{}
}

// NewCleanupService creates a new CleanupService
func NewCleanupService(repo port.Repository, postService port.PostService) *CleanupService {
	return &CleanupService{
		repo:        repo,
		postService: postService,
		quitChan:    make(chan struct{}),
	}
}

// Start starts the cleanup service
func (s *CleanupService) Start(ctx context.Context) {
	// Empty implementation
}

// Stop stops the cleanup service
func (s *CleanupService) Stop() {
	// Empty implementation
}

// CheckForArchiving checks posts for archiving based on rules
func (s *CleanupService) CheckForArchiving(ctx context.Context, currentTime time.Time) error {
	// Empty implementation
	return nil
}
