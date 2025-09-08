package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"time"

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
	post, err := s.repo.GetPost(ctx, postID)
	if err != nil {
		return nil, fmt.Errorf("post not found: %w", err)
	}

	if !post.ArchivedAt.IsZero() {
		return nil, fmt.Errorf("cannot comment on archived post")
	}

	if replyToID != "" {
		_, err := s.repo.GetComment(ctx, replyToID)
		if err != nil {
			return nil, fmt.Errorf("reply-to comment not found: %w", err)
		}
	}

	commentID, err := s.generateID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate comment ID: %w", err)
	}

	imagePath := ""
	if image != nil {
		imageKey := fmt.Sprintf("comments/%s", commentID)
		uploadedPath, err := s.storage.UploadFile(ctx, "images", imageKey, image)
		if err != nil {
			return nil, fmt.Errorf("failed to upload image: %w", err)
		}
		imagePath = uploadedPath
	}

	comment := &models.Comment{
		ID:        commentID,
		PostID:    postID,
		ReplyToID: replyToID,
		Text:      text,
		ImagePath: imagePath,
		UserID:    userID,
		UserName:  userName,
		Avatar:    avatar,
		CreatedAt: time.Now(),
	}

	err = s.repo.CreateComment(ctx, comment)
	if err != nil {
		if imagePath != "" {
			s.storage.DeleteFile(ctx, "images", imagePath)
		}

		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	return comment, nil
}

// GetComment gets a comment by ID
func (s *CommentService) GetComment(ctx context.Context, id string) (*models.Comment, error) {
	comment, err := s.repo.GetComment(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get comment: %w", err)
	}

	return comment, nil
}

// GetCommentsByPostID gets all comments for a post
func (s *CommentService) GetCommentsByPostID(ctx context.Context, postID string) ([]*models.Comment, error) {
	comments, err := s.repo.GetCommentsByPostID(ctx, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get comments: %w", err)
	}

	return comments, nil
}

// Helper methods

// generateID generates unique ID
func (s *CommentService) generateID() (string, error) {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
