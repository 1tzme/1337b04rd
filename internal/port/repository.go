package port

import (
	"context"

	"1337b04rd/internal/core/models"
)

// Repository defines the interface for database operations
type Repository interface {
	// Post operations
	CreatePost(ctx context.Context, post *models.Post) error
	GetPost(ctx context.Context, id string) (*models.Post, error)
	GetPosts(ctx context.Context, archived bool) ([]*models.Post, error)
	ArchivePost(ctx context.Context, id string) error
	DeletePost(ctx context.Context, id string) error

	// Comment operations
	CreateComment(ctx context.Context, comment *models.Comment) error
	GetComment(ctx context.Context, id string) (*models.Comment, error)
	GetCommentsByPostID(ctx context.Context, postID string) ([]*models.Comment, error)
	DeleteCommentsByPostID(ctx context.Context, postID string) error

	// User and session operations
	CreateSession(ctx context.Context, session *models.Session) error
	GetSession(ctx context.Context, id string) (*models.Session, error)
	UpdateSession(ctx context.Context, session *models.Session) error
	DeleteSession(ctx context.Context, id string) error

	// User operations
	CreateUser(ctx context.Context, user *models.User) error
	GetUser(ctx context.Context, id string) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	GetPostsByUserID(ctx context.Context, userID string) ([]*models.Post, error)
	GetCommentsByUserID(ctx context.Context, userID string) ([]*models.Comment, error)
	UpdatePostsUserName(ctx context.Context, userID string, newName string) error
	UpdateCommentsUserName(ctx context.Context, userID string, newName string) error
	UpdateSessionsUserName(ctx context.Context, userID string, newName string) error
}
