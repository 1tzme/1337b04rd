package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"time"

	"1337b04rd/internal/core/models"
	"1337b04rd/internal/port"
)

// PostService implements the ports.PostService interface
type PostService struct {
	repo    port.Repository
	storage port.Storage
}

// NewPostService creates a new PostService
func NewPostService(repo port.Repository, storage port.Storage) *PostService {
	return &PostService{
		repo:    repo,
		storage: storage,
	}
}

// CreatePost creates a new post
func (s *PostService) CreatePost(ctx context.Context, title, text string, image io.Reader, userID, userName, avatar string) (*models.Post, error) {
	postID, err := s.generateID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate post ID: %w", err)
	}

	imagePath := ""
	if image != nil {
		imageKey := fmt.Sprintf("posts/%s/image", postID)
		uploadedPath, err := s.storage.UploadFile(ctx, "posts", imageKey, image)
		if err != nil {
			return nil, fmt.Errorf("failed to upload image: %w", err)
		}
		imagePath = uploadedPath
	}

	post := &models.Post{
		ID:        postID,
		Title:     title,
		Text:      text,
		ImagePath: imagePath,
		UserID:    userID,
		UserName:  userName,
		Avatar:    avatar,
		CreatedAt: time.Now(),
	}

	err = s.repo.CreatePost(ctx, post)
	if err != nil {
		if imagePath != "" {
			cleanupErr := s.storage.DeleteFile(ctx, "post", fmt.Sprintf("posts/%s/image", postID))
			if cleanupErr != nil {
				slog.Warn("")
			}
		}
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	return post, nil
}

// GetPost gets a post by ID
func (s *PostService) GetPost(ctx context.Context, id string) (*models.Post, error) {
	if id == "" {
		return nil, fmt.Errorf("post ID cannot be empty")
	}

	post, err := s.repo.GetPost(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	return post, nil
}

// GetActivePosts gets all active posts (for catalog)
func (s *PostService) GetActivePosts(ctx context.Context) ([]*models.Post, error) {
	posts, err := s.repo.GetPosts(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get active posts: %w", err)
	}

	return posts, nil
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
	activePosts, err := s.repo.GetPosts(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get active posts: %w", err)
	}

	archivedPosts, err := s.repo.GetPosts(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("failed to get archived posts: %w", err)
	}

	allPosts := make([]*models.Post, 0, len(activePosts)+len(archivedPosts))
	allPosts = append(allPosts, activePosts...)
	allPosts = append(allPosts, archivedPosts...)

	return allPosts, nil
}

// Helper methods

// generateID generates unique ID
func (s *PostService) generateID() (string, error) {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
