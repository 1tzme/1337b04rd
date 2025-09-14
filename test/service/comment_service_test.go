package service

import (
	"context"
	"testing"

	"1337b04rd/internal/core/models"
	"1337b04rd/test/mocks"
)

func TestCreateComment(t *testing.T) {
	// Setup
	commentService := mocks.NewCommentService()
	ctx := context.Background()

	testComment := &models.Comment{
		ID:       "test-comment-id",
		PostID:   "test-post-id",
		UserID:   "test-user-id",
		UserName: "Test User",
		Text:     "Test Comment",
	}

	// Test case: successful comment creation
	t.Run("Success", func(t *testing.T) {
		err := commentService.CreateComment(ctx, testComment)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// Verify comment was created
		comments, err := commentService.GetPostComments(ctx, testComment.PostID)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if len(comments) != 1 {
			t.Errorf("Expected 1 comment, got %d", len(comments))
		}
		if comments[0].ID != testComment.ID {
			t.Errorf("Expected comment ID %s, got %s", testComment.ID, comments[0].ID)
		}
	})
}

func TestGetPostComments(t *testing.T) {
	// Setup
	commentService := mocks.NewCommentService()
	ctx := context.Background()

	testComments := []*models.Comment{
		{
			ID:       "comment-1",
			PostID:   "test-post-id",
			UserID:   "user-1",
			UserName: "User One",
			Text:     "First Comment",
		},
		{
			ID:       "comment-2",
			PostID:   "test-post-id",
			UserID:   "user-2",
			UserName: "User Two",
			Text:     "Second Comment",
		},
	}

	commentService.AddComments(testComments)

	// Test case: get comments for existing post
	t.Run("Get Existing Post Comments", func(t *testing.T) {
		comments, err := commentService.GetPostComments(ctx, "test-post-id")
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if len(comments) != 2 {
			t.Errorf("Expected 2 comments, got %d", len(comments))
		}
	})

	// Test case: get comments for non-existent post
	t.Run("Get Non-existent Post Comments", func(t *testing.T) {
		comments, err := commentService.GetPostComments(ctx, "non-existent-post")
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if len(comments) != 0 {
			t.Errorf("Expected 0 comments, got %d", len(comments))
		}
	})
}

func TestUpdateComment(t *testing.T) {
	// Setup
	commentService := mocks.NewCommentService()
	ctx := context.Background()

	testComment := &models.Comment{
		ID:       "test-comment-id",
		PostID:   "test-post-id",
		UserID:   "test-user-id",
		UserName: "Test User",
		Text:     "Original Text",
	}

	commentService.CreateComment(ctx, testComment)
	newText := "Updated Text"

	// Test case: successful update
	t.Run("Success", func(t *testing.T) {
		err := commentService.UpdateComment(ctx, testComment.PostID, testComment.ID, newText)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// Verify update
		updatedComment, err := commentService.GetPostComment(ctx, testComment.PostID, testComment.ID)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if updatedComment.Text != newText {
			t.Errorf("Expected text %s, got %s", newText, updatedComment.Text)
		}
	})

	// Test case: non-existent comment
	t.Run("Non-existent Comment", func(t *testing.T) {
		err := commentService.UpdateComment(ctx, "non-existent-post", "non-existent-comment", newText)
		if err != mocks.ErrNotFound {
			t.Errorf("Expected ErrNotFound, got %v", err)
		}
	})
}

func TestDeleteComment(t *testing.T) {
	// Setup
	commentService := mocks.NewCommentService()
	ctx := context.Background()

	testComment := &models.Comment{
		ID:       "test-comment-id",
		PostID:   "test-post-id",
		UserID:   "test-user-id",
		UserName: "Test User",
		Text:     "Test Comment",
	}

	commentService.CreateComment(ctx, testComment)

	// Test case: successful deletion
	t.Run("Success", func(t *testing.T) {
		err := commentService.DeleteComment(ctx, testComment.PostID, testComment.ID)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// Verify deletion
		deletedComment, err := commentService.GetPostComment(ctx, testComment.PostID, testComment.ID)
		if err != mocks.ErrNotFound {
			t.Errorf("Expected ErrNotFound, got %v", err)
		}
		if deletedComment != nil {
			t.Error("Expected nil for deleted comment")
		}
	})

	// Test case: non-existent comment
	t.Run("Non-existent Comment", func(t *testing.T) {
		err := commentService.DeleteComment(ctx, "non-existent-post", "non-existent-comment")
		if err != mocks.ErrNotFound {
			t.Errorf("Expected ErrNotFound, got %v", err)
		}
	})
}
