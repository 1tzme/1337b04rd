package mocks

import (
	"context"

	"1337b04rd/internal/core/models"
)

type CommentService struct {
	comments []*models.Comment
}

func NewCommentService() *CommentService {
	return &CommentService{
		comments: make([]*models.Comment, 0),
	}
}

func (s *CommentService) GetPostComments(ctx context.Context, postID string) ([]*models.Comment, error) {
	var result []*models.Comment
	for _, c := range s.comments {
		if c.PostID == postID {
			result = append(result, c)
		}
	}
	return result, nil
}

func (s *CommentService) GetPostComment(ctx context.Context, postID, commentID string) (*models.Comment, error) {
	for _, c := range s.comments {
		if c.PostID == postID && c.ID == commentID {
			return c, nil
		}
	}
	return nil, ErrNotFound
}

func (s *CommentService) CreateComment(ctx context.Context, comment *models.Comment) error {
	s.comments = append(s.comments, comment)
	return nil
}

func (s *CommentService) UpdateComment(ctx context.Context, postID, commentID, text string) error {
	for _, c := range s.comments {
		if c.PostID == postID && c.ID == commentID {
			c.Text = text
			return nil
		}
	}
	return ErrNotFound
}

func (s *CommentService) DeleteComment(ctx context.Context, postID, commentID string) error {
	for i, c := range s.comments {
		if c.PostID == postID && c.ID == commentID {
			s.comments = append(s.comments[:i], s.comments[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (s *CommentService) AddComments(comments []*models.Comment) {
	s.comments = append(s.comments, comments...)
}
