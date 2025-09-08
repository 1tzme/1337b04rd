package database

import (
	"context"

	"1337b04rd/internal/core/models"
)

// GetPostsByUserID gets all posts by a specific user
func (r *PostgresRepository) GetPostsByUserID(ctx context.Context, userID string) ([]*models.Post, error) {
	query := `SELECT id, title, text, image_path, user_id, user_name, avatar, created_at FROM posts WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query, userID)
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

// GetCommentsByUserID gets all comments by a specific user
func (r *PostgresRepository) GetCommentsByUserID(ctx context.Context, userID string) ([]*models.Comment, error) {
	query := `SELECT id, post_id, reply_to_id, text, image_path, user_id, user_name, avatar, created_at FROM comments WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query, userID)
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
