package ports

import (
	"context"
	"io"
	"time"

	"1337b04rd/internal/domain/models"
)

// PostService defines the interface for post operations
type PostService interface {
	// Create a new post
	CreatePost(ctx context.Context, title, text string, image io.Reader, userID, userName, avatar string) (*models.Post, error)

	// Get a post by ID
	GetPost(ctx context.Context, id string) (*models.Post, error)

	// Get all posts (for catalog)
	GetActivePosts(ctx context.Context) ([]*models.Post, error)

	// Get all posts including archived ones (for archive page)
	GetAllPosts(ctx context.Context) ([]*models.Post, error)

	// Archive a post
	ArchivePost(ctx context.Context, id string) error

	// Delete a post
	DeletePost(ctx context.Context, id string) error
}

// CommentService defines the interface for comment operations
type CommentService interface {
	// Create a new comment
	CreateComment(ctx context.Context, postID, replyToID, text string, image io.Reader, userID, userName, avatar string) (*models.Comment, error)

	// Get a comment by ID
	GetComment(ctx context.Context, id string) (*models.Comment, error)

	// Get all comments for a post
	GetCommentsByPostID(ctx context.Context, postID string) ([]*models.Comment, error)
}

// UserService defines the interface for user operations
type UserService interface {
	// Create a new user
	CreateUser(ctx context.Context) (*models.User, error)

	// Get a user by ID
	GetUser(ctx context.Context, id string) (*models.User, error)

	// Update a user's name
	UpdateUserName(ctx context.Context, id string, name string) error
}

// SessionService defines the interface for session operations
type SessionService interface {
	// Create a new session
	CreateSession(ctx context.Context, userID string) (*models.Session, error)

	// Get a session by ID
	GetSession(ctx context.Context, id string) (*models.Session, error)

	// Validate a session
	ValidateSession(ctx context.Context, id string) (bool, *models.Session, error)

	// Delete a session
	DeleteSession(ctx context.Context, id string) error
}

// CleanupService defines the interface for cleanup operations
type CleanupService interface {
	// Start the cleanup service (to move posts to archive)
	Start(ctx context.Context)

	// Stop the cleanup service
	Stop()

	// Check posts for archiving (called by ticker)
	CheckForArchiving(ctx context.Context, currentTime time.Time) error
}
