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
	slog.Info("Creating comment", slog.String("postID", postID), slog.String("userID", userID))

	post, err := s.repo.GetPost(ctx, postID)
	if err != nil {
		slog.Error("Failed to get post from repository", slog.String("postID", postID), slog.String("error", err.Error()))
		return nil, fmt.Errorf("post not found: %w", err)
	}

	if !post.ArchivedAt.IsZero() {
		slog.Warn("Attempted to comment on archived post", slog.String("postID", postID))
		return nil, fmt.Errorf("cannot comment on archived post")
	}

	if replyToID != "" {
		if _, err := s.repo.GetComment(ctx, replyToID); err != nil {
			slog.Error("Failed to get reply-to comment", slog.String("replyToID", replyToID), slog.String("error", err.Error()))
			return nil, fmt.Errorf("reply-to comment not found: %w", err)
		}
	}

	commentID, err := s.generateID()
	if err != nil {
		slog.Error("Failed to generate comment ID", slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to generate comment ID: %w", err)
	}

	imagePath := ""
	if image != nil {
		imageKey := fmt.Sprintf("comment-%s", commentID)
		uploadedPath, err := s.storage.UploadFile(ctx, imageKey, image)
		if err != nil {
			slog.Error("Failed to upload content image", slog.String("commentID", commentID), slog.String("error", err.Error()))
			return nil, fmt.Errorf("failed to upload image: %w", err)
		}
		imagePath = uploadedPath
		slog.Info("Comment image uploaded", slog.String("commentID", commentID), slog.String("imagePath", imagePath))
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

	if err := s.repo.CreateComment(ctx, comment); err != nil {
		slog.Error("Failed to create comment", slog.String("commentID", commentID), slog.String("error", err.Error()))
		if imagePath != "" {
			if cleanupErr := s.storage.DeleteFile(ctx, "images", imagePath); cleanupErr != nil {
				slog.Error("Failed to cleanup uploaded image after comment creation error", slog.String("imagePath", imagePath), slog.String("error", err.Error()))
			}
		}

		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	slog.Info("Comment created successfully", slog.String("commentID", commentID), slog.String("postID", postID))
	return comment, nil
}

// GetComment gets a comment by ID
func (s *CommentService) GetComment(ctx context.Context, id string) (*models.Comment, error) {
	slog.Info("Getting comment", slog.String("commentID", id))

	comment, err := s.repo.GetComment(ctx, id)
	if err != nil {
		slog.Error("Failed to get comment", slog.String("commentID", id), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to get comment: %w", err)
	}

	slog.Info("Comment retrieved successfully", slog.String("commentID", id))
	return comment, nil
}

// GetCommentsByPostID gets all comments for a post
func (s *CommentService) GetCommentsByPostID(ctx context.Context, postID string) ([]*models.Comment, error) {
	slog.Info("Getting comments for post", slog.String("postID", postID))

	comments, err := s.repo.GetCommentsByPostID(ctx, postID)
	if err != nil {
		slog.Error("Failed to get comments for post", slog.String("postID", postID), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to get comments: %w", err)
	}
	sortedComments := s.sortCommentsByReplies(comments)

	slog.Info("Comments retrieved successfully", slog.String("postID", postID), slog.Int("count", len(comments)))
	return sortedComments, nil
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

// sortCommentsByReplies sorts comments so that replies appear after their parent comments
func (s *CommentService) sortCommentsByReplies(comments []*models.Comment) []*models.Comment {
	commentMap := make(map[string]*models.Comment)
	for _, comment := range comments {
		commentMap[comment.ID] = comment
	}

	repliesMap := make(map[string][]*models.Comment)
	var rootComments []*models.Comment

	for _, comment := range comments {
		if comment.ReplyToID == "" {
			rootComments = append(rootComments, comment)
		} else {
			repliesMap[comment.ReplyToID] = append(repliesMap[comment.ReplyToID], comment)
		}
	}

	var sortedComments []*models.Comment
	var addComment func(comment *models.Comment, depth int)
	addComment = func(comment *models.Comment, depth int) {
		comment.ReplyDepth = depth
		sortedComments = append(sortedComments, comment)

		if replies, exists := repliesMap[comment.ID]; exists {
			for _, reply := range replies {
				addComment(reply, depth+1)
			}
		}
	}
	for _, rootComment := range rootComments {
		addComment(rootComment, 0)
	}

	return sortedComments
}
