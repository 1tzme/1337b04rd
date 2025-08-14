package service

import (
	"context"
	"time"

	"1337b04rd/internal/ports"
)

// CleanupService implements the ports.CleanupService interface
type CleanupService struct {
	repo        ports.Repository
	postService ports.PostService
	quitChan    chan struct{}
}

// NewCleanupService creates a new CleanupService
func NewCleanupService(repo ports.Repository, postService ports.PostService) *CleanupService {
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
