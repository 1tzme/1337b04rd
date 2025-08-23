package service

import (
	"context"
	"io"

	"1337b04rd/internal/core/models"
	"1337b04rd/internal/ports"
)

// PostService implements the ports.PostService interface
type PostService struct {
	repo    ports.Repository
	storage ports.Storage
}

// NewPostService creates a new PostService
func NewPostService(repo ports.Repository, storage ports.Storage) *PostService {
	return &PostService{
		repo:    repo,
		storage: storage,
	}
}

// CreatePost creates a new post
func (s *PostService) CreatePost(ctx context.Context, title, text string, image io.Reader, userID, userName, avatar string) (*models.Post, error) {
	// Empty implementation
	return nil, nil
}

// GetPost gets a post by ID
func (s *PostService) GetPost(ctx context.Context, id string) (*models.Post, error) {
	// Empty implementation
	return nil, nil
}

// GetActivePosts gets all active posts (for catalog)
func (s *PostService) GetActivePosts(ctx context.Context) ([]*models.Post, error) {
	// Empty implementation
	return nil, nil
}

// ArchivePost archives a post
func (s *PostService) ArchivePost(ctx context.Context, id string) error {
	// TODO: Implement archiving logic
	return nil
}

// DeletePost deletes a post
func (s *PostService) DeletePost(ctx context.Context, id string) error {
	// TODO: Implement delete logic
	return nil
}

// GetAllPosts gets all posts including archived ones
func (s *PostService) GetAllPosts(ctx context.Context) ([]*models.Post, error) {
	// TODO: Implement get all posts logic
	return nil, nil
}
