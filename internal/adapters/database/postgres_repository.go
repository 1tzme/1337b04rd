// TODO: Implement missing repository methods and improve SQL queries as needed
package database

import (
	"context"
	"database/sql"

	"1337b04rd/internal/domain/models"
)

// PostgresRepository implements the ports.Repository interface
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository creates a new PostgresRepository
func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

// CreatePost creates a new post in the database
func (r *PostgresRepository) CreatePost(ctx context.Context, post *models.Post) error {
	query := `INSERT INTO posts (id, title, text, image_path, user_id, user_name, avatar, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.ExecContext(ctx, query, post.ID, post.Title, post.Text, post.ImagePath, post.UserID, post.UserName, post.Avatar, post.CreatedAt)
	return err
}

// GetPost gets a post by ID from the database
func (r *PostgresRepository) GetPost(ctx context.Context, id string) (*models.Post, error) {
	query := `SELECT id, title, text, image_path, user_id, user_name, avatar, created_at FROM posts WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)
	var post models.Post
	err := row.Scan(&post.ID, &post.Title, &post.Text, &post.ImagePath, &post.UserID, &post.UserName, &post.Avatar, &post.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &post, nil
}

// GetPosts gets all posts from the database
func (r *PostgresRepository) GetPosts(ctx context.Context, archived bool) ([]*models.Post, error) {
	query := `SELECT id, title, text, image_path, user_id, user_name, avatar, created_at FROM posts`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var posts []*models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.Title, &post.Text, &post.ImagePath, &post.UserID, &post.UserName, &post.Avatar, &post.CreatedAt)
		if err != nil {
			return nil, err
		}
		posts = append(posts, &post)
	}
	return posts, nil
}

// ArchivePost archives a post in the database
func (r *PostgresRepository) ArchivePost(ctx context.Context, id string) error {
	return nil
}

// DeletePost deletes a post from the database
func (r *PostgresRepository) DeletePost(ctx context.Context, id string) error {
	query := `DELETE FROM posts WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// CreateComment creates a new comment in the database
func (r *PostgresRepository) CreateComment(ctx context.Context, comment *models.Comment) error {
	// Empty implementation
	return nil
}

// GetComment gets a comment by ID from the database
func (r *PostgresRepository) GetComment(ctx context.Context, id string) (*models.Comment, error) {
	// Empty implementation
	return nil, nil
}

// GetCommentsByPostID gets all comments for a post from the database
func (r *PostgresRepository) GetCommentsByPostID(ctx context.Context, postID string) ([]*models.Comment, error) {
	// Empty implementation
	return nil, nil
}

// CreateSession creates a new session in the database
func (r *PostgresRepository) CreateSession(ctx context.Context, session *models.Session) error {
	// Empty implementation
	return nil
}

// GetSession gets a session by ID from the database
func (r *PostgresRepository) GetSession(ctx context.Context, id string) (*models.Session, error) {
	// Empty implementation
	return nil, nil
}

// UpdateSession updates a session in the database
func (r *PostgresRepository) UpdateSession(ctx context.Context, session *models.Session) error {
	// Empty implementation
	return nil
}

// DeleteSession deletes a session from the database
func (r *PostgresRepository) DeleteSession(ctx context.Context, id string) error {
	// Empty implementation
	return nil
}

// CreateUser creates a new user in the database
func (r *PostgresRepository) CreateUser(ctx context.Context, user *models.User) error {
	// Empty implementation
	return nil
}

// GetUser gets a user by ID from the database
func (r *PostgresRepository) GetUser(ctx context.Context, id string) (*models.User, error) {
	// Empty implementation
	return nil, nil
}

// UpdateUser updates a user in the database
func (r *PostgresRepository) UpdateUser(ctx context.Context, user *models.User) error {
	// Empty implementation
	return nil
}