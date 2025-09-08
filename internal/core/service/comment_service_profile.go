package service

import (
	"context"

	"1337b04rd/internal/core/models"
)

// GetCommentsByUserID gets all comments by a specific user
func (s *CommentService) GetCommentsByUserID(ctx context.Context, userID string) ([]*models.Comment, error) {
	return s.repo.GetCommentsByUserID(ctx, userID)
}
