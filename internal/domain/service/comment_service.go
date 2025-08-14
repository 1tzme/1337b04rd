package service

import (
	"context"
	"io"

	"1337b04rd/internal/domain/models"
	"1337b04rd/internal/ports"
)

// CommentService implements the ports.CommentService interface
type CommentService struct {
	repo    ports.Repository
	storage ports.Storage
}

// NewCommentService creates a new CommentService
func NewCommentService(repo ports.Repository, storage ports.Storage) *CommentService {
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
