package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"1337b04rd/internal/port"
)

// CleanupService implements the ports.CleanupService interface
type CleanupService struct {
	repo           port.Repository
	postService    port.PostService
	commentService *CommentService
	quitChan       chan struct{}
	ticker         *time.Ticker
	running        bool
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
	s.running = true
	s.ticker = time.NewTicker(1 * time.Minute)

	for {
		select {
		case <-ctx.Done():
			slog.Info("Cleaup service stopped due to context cancellation")
			s.cleanup()
			return
		case <-s.quitChan:
			slog.Info("Cleanup service stopped")
			s.cleanup()
			return
		case currentTime := <-s.ticker.C:
			if err := s.CheckForArchiving(ctx, currentTime); err != nil {
				slog.Error("Error during cleaup check", slog.String("error", err.Error()))
			}
		}
	}
}

// Stop stops the cleanup service
func (s *CleanupService) Stop() {
	if !s.running {
		return
	}

	slog.Info("Stopping cleanup service")
	close(s.quitChan)
}

// CheckForArchiving checks posts for archiving based on rules
func (s *CleanupService) CheckForArchiving(ctx context.Context, currentTime time.Time) error {
	slog.Info("Running cleanup check", slog.Time("currentTime", currentTime))

	posts, err := s.postService.GetActivePosts(ctx)
	if err != nil {
		slog.Error("Failed to get active posts", slog.String("error", err.Error()))
		return fmt.Errorf("failed to get active posts: %w", err)
	}

	archivedPostsCount := 0

	for _, post := range posts {
		shouldArchive, err := s.shouldArchivePost(ctx, post.ID, post.CreatedAt, currentTime)
		if err != nil {
			slog.Error("Failed to check if post should be archived", slog.String("postID", post.ID), slog.String("error", err.Error()))
			continue
		}

		if shouldArchive {
			err := s.postService.ArchivePost(ctx, post.ID)
			if err != nil {
				slog.Error("Failed to archive post", slog.String("postID", post.ID), slog.String("error", err.Error()))
				continue
			}
			archivedPostsCount++
			slog.Info("Post archived", slog.String("postID", post.ID))
		}
	}

	slog.Info("Cleanup completed", slog.Int("archivedPosts", archivedPostsCount))
	return nil
}

func (s *CleanupService) shouldArchivePost(ctx context.Context, postID string, postCreatedAt time.Time, currentTime time.Time) (bool, error) {
	var lastCommentTime time.Time
	hasComments := false

	if s.commentService != nil {
		comments, err := s.commentService.GetCommentsByPostID(ctx, postID)
		if err != nil {
			slog.Error("Failed to get comments for post archive check", slog.String("postID", postID), slog.String("error", err.Error()))
			return false, err
		}

		if len(comments) > 0 {
			hasComments = true
			lastCommentTime = comments[0].CreatedAt
			for _, comment := range comments {
				if comment.CreatedAt.After(lastCommentTime) {
					lastCommentTime = comment.CreatedAt
				}
			}
		}
	}

	if !hasComments {
		tenMinAgo := currentTime.Add(-10 * time.Minute)
		if postCreatedAt.Before(tenMinAgo) {
			slog.Info("Post should be archived (no comments)",
				slog.String("postID", postID),
				slog.Time("postCreatedAt", postCreatedAt),
				slog.Time("currentTime", currentTime))
			return true, nil
		}
	} else {
		fifteenMinAgo := currentTime.Add(-15 * time.Minute)
		if lastCommentTime.Before(fifteenMinAgo) {
			slog.Info("Post should be archived (inactive comments)",
				slog.String("postID", postID),
				slog.Time("lastComment", lastCommentTime),
				slog.Time("currentTime", currentTime))
			return true, nil
		}
	}

	return false, nil
}

func (s *CleanupService) cleanup() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
	s.running = false
}
