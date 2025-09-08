package port

import (
	"context"
	"io"
	"time"

	"1337b04rd/internal/core/models"
)

// PostService defines the interface for post operations
type PostService interface {
	CreatePost(ctx context.Context, title, text string, image io.Reader, userID, userName, avatar string) (*models.Post, error)
	GetPost(ctx context.Context, id string) (*models.Post, error)
	GetActivePosts(ctx context.Context) ([]*models.Post, error)
	GetAllPosts(ctx context.Context) ([]*models.Post, error)
	GetPostsByUserID(ctx context.Context, userID string) ([]*models.Post, error)
	ArchivePost(ctx context.Context, id string) error
	DeletePost(ctx context.Context, id string) error
}

// CommentService defines the interface for comment operations
type CommentService interface {
	CreateComment(ctx context.Context, postID, replyToID, text string, image io.Reader, userID, userName, avatar string) (*models.Comment, error)
	GetComment(ctx context.Context, id string) (*models.Comment, error)
	GetCommentsByPostID(ctx context.Context, postID string) ([]*models.Comment, error)
	GetCommentsByUserID(ctx context.Context, userID string) ([]*models.Comment, error)
}

// UserService defines the interface for user operations
type UserService interface {
	CreateUser(ctx context.Context) (*models.User, error)
	GetUser(ctx context.Context, id string) (*models.User, error)
	UpdateUserName(ctx context.Context, id string, name string) error
}

// SessionService defines the interface for session operations
type SessionService interface {
	CreateSession(ctx context.Context, userID string) (*models.Session, error)
	GetSession(ctx context.Context, id string) (*models.Session, error)
	DeleteSession(ctx context.Context, id string) error
}

// CleanupService defines the interface for cleanup operations
type CleanupService interface {
	Start(ctx context.Context)
	Stop()
	CheckForArchiving(ctx context.Context, currentTime time.Time) error
}
