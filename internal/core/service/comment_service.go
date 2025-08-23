package service

import (
	"context"
	"io"

	"1337b04rd/internal/core/models"
	"1337b04rd/internal/port"
)

// CommentService implements the ports.CommentService interface
type CommentService struct {
	repo    port.Repository
	storage port.Storage
}

// NewCommentService creates a new CommentService
func NewCommentService(repo port.Repository, storage port.Storage) *CommentService {
	return &CommentService{
		repo:    repo,
		storage: storage,
	}
}

// CreateComment creates a new comment
func (s *CommentService) CreateComment(ctx context.Context, postID, replyToID, text string, image io.Reader, userID, userName, avatar string) (*models.Comment, error) {
	// Empty implementation
	return nil, nil
}

// GetComment gets a comment by ID
func (s *CommentService) GetComment(ctx context.Context, id string) (*models.Comment, error) {
	// Empty implementation
	return nil, nil
}

// GetCommentsByPostID gets all comments for a post
func (s *CommentService) GetCommentsByPostID(ctx context.Context, postID string) ([]*models.Comment, error) {
	// Empty implementation
	return nil, nil
}
