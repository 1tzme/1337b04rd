// TODO: Implement missing repository methods and improve SQL queries as needed
package database

import (
	"context"
	"database/sql"
	"time"

	"1337b04rd/internal/core/models"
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
	query := `SELECT id, title, text, image_path, user_id, user_name, avatar, created_at, archived_at FROM posts WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)
	var post models.Post
	var archivedAt sql.NullTime
	err := row.Scan(&post.ID, &post.Title, &post.Text, &post.ImagePath, &post.UserID, &post.UserName, &post.Avatar, &post.CreatedAt, &archivedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if archivedAt.Valid {
		post.ArchivedAt = archivedAt.Time
	}
	return &post, nil
}

// GetPosts gets all posts from the database
func (r *PostgresRepository) GetPosts(ctx context.Context, archived bool) ([]*models.Post, error) {
	query := ""
	if archived {
		query = `SELECT id, title, text, image_path, user_id, user_name, avatar, created_at, archived_at 
		         FROM posts 
		         WHERE archived_at IS NOT NULL 
		         ORDER BY created_at DESC`
	} else {
		query = `SELECT id, title, text, image_path, user_id, user_name, avatar, created_at, archived_at 
		         FROM posts 
		         WHERE archived_at IS NULL 
		         ORDER BY created_at DESC`
	}
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		var post models.Post
		var archivedAt sql.NullTime
		err := rows.Scan(&post.ID, &post.Title, &post.Text, &post.ImagePath, &post.UserID, &post.UserName, &post.Avatar, &post.CreatedAt, &archivedAt)
		if err != nil {
			return nil, err
		}
		if archivedAt.Valid {
			post.ArchivedAt = archivedAt.Time
		}

		posts = append(posts, &post)
	}

	return posts, nil
}

// ArchivePost archives a post in the database
func (r *PostgresRepository) ArchivePost(ctx context.Context, id string) error {
	query := `UPDATE posts SET archived_at = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, time.Now(), id)
	return err
}

// DeletePost deletes a post from the database
func (r *PostgresRepository) DeletePost(ctx context.Context, id string) error {
	query := `DELETE FROM posts WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// CreateComment creates a new comment in the database
func (r *PostgresRepository) CreateComment(ctx context.Context, comment *models.Comment) error {
	query := `INSERT INTO comments (id, post_id, reply_to_id, text, image_path, user_id, user_name, avatar, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.ExecContext(ctx, query, comment.ID, comment.PostID, comment.ReplyToID, comment.Text, comment.ImagePath, comment.UserID, comment.UserName, comment.Avatar, comment.CreatedAt)
	return err
}

// GetComment gets a comment by ID from the database
func (r *PostgresRepository) GetComment(ctx context.Context, id string) (*models.Comment, error) {
	query := `SELECT id, post_id, reply_to_id, text, image_path, user_id, user_name, avatar, created_at FROM comments WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	var comment models.Comment

	err := row.Scan(&comment.ID, &comment.PostID, &comment.ReplyToID, &comment.Text, &comment.ImagePath, &comment.UserID, &comment.UserName, &comment.Avatar, &comment.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &comment, nil
}

// GetCommentsByPostID gets all comments for a post from the database
func (r *PostgresRepository) GetCommentsByPostID(ctx context.Context, postID string) ([]*models.Comment, error) {
	query := `SELECT id, post_id, reply_to_id, text, image_path, user_id, user_name, avatar, created_at FROM comments WHERE post_id = $1 ORDER BY created_at ASC`
	rows, err := r.db.QueryContext(ctx, query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*models.Comment
	for rows.Next() {
		var comment models.Comment
		err := rows.Scan(&comment.ID, &comment.PostID, &comment.ReplyToID, &comment.Text, &comment.ImagePath, &comment.UserID, &comment.UserName, &comment.Avatar, &comment.CreatedAt)
		if err != nil {
			return nil, err
		}

		comments = append(comments, &comment)
	}
	return comments, nil
}

// DeleteCommentsByPostID deletes all comments for a post from the database
func (r *PostgresRepository) DeleteCommentsByPostID(ctx context.Context, postID string) error {
	query := `DELETE FROM comments WHERE post_id = $1`
	_, err := r.db.ExecContext(ctx, query, postID)
	return err
}

// CreateSession creates a new session in the database
func (r *PostgresRepository) CreateSession(ctx context.Context, session *models.Session) error {
	query := `INSERT INTO sessions (id, user_id, user_name, avatar, expires_at) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.ExecContext(ctx, query, session.ID, session.UserID, session.UserName, session.Avatar, session.ExpiresAt)
	return err
}

// GetSession gets a session by ID from the database
func (r *PostgresRepository) GetSession(ctx context.Context, id string) (*models.Session, error) {
	query := `SELECT id, user_id, user_name, avatar, expires_at FROM sessions WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)
	var session models.Session
	err := row.Scan(&session.ID, &session.UserID, &session.UserName, &session.Avatar, &session.ExpiresAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &session, nil
}

// UpdateSession updates a session in the database
func (r *PostgresRepository) UpdateSession(ctx context.Context, session *models.Session) error {
	query := `UPDATE sessions SET user_id = $1, user_name = $2, avatar = $3, expires_at = $4 WHERE id = $5`
	_, err := r.db.ExecContext(ctx, query, session.UserID, session.UserName, session.Avatar, session.ExpiresAt, session.ID)
	return err
}

// DeleteSession deletes a session from the database
func (r *PostgresRepository) DeleteSession(ctx context.Context, id string) error {
	query := `DELETE FROM sessions WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// CreateUser creates a new user in the database
func (r *PostgresRepository) CreateUser(ctx context.Context, user *models.User) error {
	query := `INSERT INTO users (id, name, avatar) VALUES ($1, $2, $3)`
	_, err := r.db.ExecContext(ctx, query, user.ID, user.Name, user.Avatar)
	return err
}

// GetUser gets a user by ID from the database
func (r *PostgresRepository) GetUser(ctx context.Context, id string) (*models.User, error) {
	query := `SELECT id, name, avatar FROM users WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)
	var user models.User
	err := row.Scan(&user.ID, &user.Name, &user.Avatar)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Get user's sessions
	sessionsQuery := `SELECT id, user_id, user_name, avatar, expires_at FROM sessions WHERE user_id = $1`
	rows, err := r.db.QueryContext(ctx, sessionsQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var session models.Session
		err := rows.Scan(&session.ID, &session.UserID, &session.UserName, &session.Avatar, &session.ExpiresAt)
		if err != nil {
			return nil, err
		}
		user.Sessions = append(user.Sessions, session)
	}

	return &user, nil
}

// UpdateUser updates a user in the database
func (r *PostgresRepository) UpdateUser(ctx context.Context, user *models.User) error {
	query := `UPDATE users SET name = $1, avatar = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, user.Name, user.Avatar, user.ID)
	return err
}

// UpdatePostsUserName updates the username in all posts by a user
func (r *PostgresRepository) UpdatePostsUserName(ctx context.Context, userID string, newName string) error {
	query := `UPDATE posts SET user_name = $1 WHERE user_id = $2`
	_, err := r.db.ExecContext(ctx, query, newName, userID)
	return err
}

// UpdateCommentsUserName updates the username in all comments by a user
func (r *PostgresRepository) UpdateCommentsUserName(ctx context.Context, userID string, newName string) error {
	query := `UPDATE comments SET user_name = $1 WHERE user_id = $2`
	_, err := r.db.ExecContext(ctx, query, newName, userID)
	return err
}

// UpdateSessionsUserName updates the username in all sessions for a user
func (r *PostgresRepository) UpdateSessionsUserName(ctx context.Context, userID string, newName string) error {
	query := `UPDATE sessions SET user_name = $1 WHERE user_id = $2`
	_, err := r.db.ExecContext(ctx, query, newName, userID)
	return err
}
