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
	slog.Info("Creating new post", slog.String("title", title), slog.String("userID", userID), slog.String("userName", userName))

	postID, err := s.generateID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate post ID: %w", err)
	}

	imagePath := ""
	if image != nil {
		imageKey := fmt.Sprintf("post-%s", postID)
		uploadedPath, err := s.storage.UploadFile(ctx, imageKey, image)
		if err != nil {
			slog.Error("Failed to upload post image", slog.String("postID", postID), slog.String("error", err.Error()))
			return nil, fmt.Errorf("failed to upload image: %w", err)
		}
		imagePath = uploadedPath
		slog.Info("Post image uploaded successfully", slog.String("postID", postID), slog.String("imagePath", imagePath))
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

	if err := s.repo.CreatePost(ctx, post); err != nil {
		slog.Error("Failed to save post to repository", slog.String("postID", postID), slog.String("error", err.Error()))
		if imagePath != "" {
			if cleanupErr := s.storage.DeleteFile(ctx, "post", fmt.Sprintf("posts/%s/image", postID)); cleanupErr != nil {
				slog.Warn("Failed to cleanup uploaded image after post creation error", slog.String("postID", postID), slog.String("imagePath", imagePath), slog.String("error", cleanupErr.Error()))
			}
		}
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	slog.Info("Post created successfully", slog.String("postID", postID), slog.String("title", title))

	return post, nil
}

// GetPost gets a post by ID
func (s *PostService) GetPost(ctx context.Context, id string) (*models.Post, error) {
	slog.Info("Getting post by ID", slog.String("postID", id))
	if id == "" {
		slog.Warn("Attempted to get post with empty ID")
		return nil, fmt.Errorf("post ID cannot be empty")
	}

	post, err := s.repo.GetPost(ctx, id)
	if err != nil {
		slog.Error("Failed to get post from repository", slog.String("postID", id), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	if post == nil {
		slog.Warn("Post not found", slog.String("postID", id))
		return nil, fmt.Errorf("post not found with ID: %s", id)
	}

	slog.Info("Post retrieved successfully", slog.String("postID", id), slog.String("title", post.Title))

	return post, nil
}

// GetActivePosts gets all active posts (for catalog)
func (s *PostService) GetActivePosts(ctx context.Context) ([]*models.Post, error) {
	slog.Info("Getting active posts for catalog")

	posts, err := s.repo.GetPosts(ctx, false)
	if err != nil {
		slog.Error("Failed to get active posts from repository", slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to get active posts: %w", err)
	}

	slog.Info("Active posts retrieved successfully", slog.Int("count", len(posts)))

	return posts, nil
}

// ArchivePost archives a post
func (s *PostService) ArchivePost(ctx context.Context, id string) error {
	slog.Info("Archiving post", slog.String("postID", id))

	post, err := s.repo.GetPost(ctx, id)
	if err != nil {
		slog.Error("Failed to get post for archiving", slog.String("postID", id), slog.String("error", err.Error()))
		return fmt.Errorf("failed to get post for archiving: %w", err)
	}

	if !post.ArchivedAt.IsZero() {
		slog.Info("Post is already archived", slog.String("postID", id))
		return nil
	}

	if err := s.repo.ArchivePost(ctx, id); err != nil {
		slog.Error("Failed to archive post", slog.String("postID", id), slog.String("error", err.Error()))
		return fmt.Errorf("failed to archive post: %w", err)
	}

	slog.Info("Post archived successfully", slog.String("postID", id))
	return nil
}

// DeletePost deletes a post
func (s *PostService) DeletePost(ctx context.Context, id string) error {
	slog.Info("Deleting post", slog.String("postID", id))

	post, err := s.repo.GetPost(ctx, id)
	if err != nil {
		slog.Error("Failed to get post for deletion", slog.String("postID", id), slog.String("error", err.Error()))
		return fmt.Errorf("failed to get post for deletion: %w", err)
	}

	// Delete any attached image file
	if post.ImagePath != "" {
		if err := s.storage.DeleteFile(ctx, "posts", post.ImagePath); err != nil {
			slog.Warn("Failed to delete post image file",
				slog.String("postID", id),
				slog.String("imagePath", post.ImagePath),
				slog.String("error", err.Error()))
			// Continue with post deletion even if image deletion fails
		} else {
			slog.Info("Post image deleted", slog.String("postID", id), slog.String("imagePath", post.ImagePath))
		}
	}

	// Get all comments for the post to delete their images
	comments, err := s.repo.GetCommentsByPostID(ctx, id)
	if err != nil {
		slog.Error("Failed to get comments for post before deletion", slog.String("postID", id), slog.String("error", err.Error()))
		// Continue with post deletion even if we can't get comments
	} else {
		// Delete all comment images from storage
		for _, comment := range comments {
			if comment.ImagePath != "" {
				if err := s.storage.DeleteFile(ctx, "comments", comment.ImagePath); err != nil {
					slog.Warn("Failed to delete comment image file",
						slog.String("commentID", comment.ID),
						slog.String("imagePath", comment.ImagePath),
						slog.String("error", err.Error()))
					// Continue deleting other images even if one fails
				} else {
					slog.Info("Comment image deleted", slog.String("commentID", comment.ID), slog.String("imagePath", comment.ImagePath))
				}
			}
		}
	}

	// Delete all comments associated with the post
	if err := s.repo.DeleteCommentsByPostID(ctx, id); err != nil {
		slog.Error("Failed to delete comments for post", slog.String("postID", id), slog.String("error", err.Error()))
		return fmt.Errorf("failed to delete post comments: %w", err)
	}
	slog.Info("Post comments deleted successfully", slog.String("postID", id))

	// Delete the post from the database
	if err := s.repo.DeletePost(ctx, id); err != nil {
		slog.Error("Failed to delete post from database", slog.String("postID", id), slog.String("error", err.Error()))
		return fmt.Errorf("failed to delete post: %w", err)
	}

	slog.Info("Post deleted successfully", slog.String("postID", id))
	return nil
}

// GetAllPosts gets all posts including archived ones
func (s *PostService) GetAllPosts(ctx context.Context) ([]*models.Post, error) {
	slog.Info("Getting all posts including archived")

	activePosts, err := s.repo.GetPosts(ctx, false)
	if err != nil {
		slog.Error("Failed to get active posts", slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to get active posts: %w", err)
	}

	archivedPosts, err := s.repo.GetPosts(ctx, true)
	if err != nil {
		slog.Error("Failed to get archived posts", slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to get archived posts: %w", err)
	}

	allPosts := make([]*models.Post, 0, len(activePosts)+len(archivedPosts))
	allPosts = append(allPosts, activePosts...)
	allPosts = append(allPosts, archivedPosts...)

	slog.Info("All posts retrieved successfully", slog.Int("activeCount", len(activePosts)), slog.Int("archivedCount", len(archivedPosts)), slog.Int("totalCount", len(allPosts)))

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
