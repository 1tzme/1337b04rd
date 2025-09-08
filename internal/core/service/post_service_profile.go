package service

import (
	"context"

	"1337b04rd/internal/core/models"
)

// GetPostsByUserID gets all posts by a specific user
func (s *PostService) GetPostsByUserID(ctx context.Context, userID string) ([]*models.Post, error) {
	return s.repo.GetPostsByUserID(ctx, userID)
}
