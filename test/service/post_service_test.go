package service

import (
	"bytes"
	"context"
	"testing"

	"1337b04rd/test/mocks"
)

func TestCreatePost(t *testing.T) {
	// Setup
	postService := mocks.NewMockPostService()
	ctx := context.Background()
	testTitle := "Test Post"
	testText := "Test Content"
	testImage := bytes.NewBufferString("fake image data")
	testUserID := "test-user-id"
	testUserName := "Test User"
	testAvatar := "test-avatar"

	// Test case: successful post creation
	t.Run("Success", func(t *testing.T) {
		post, err := postService.CreatePost(ctx, testTitle, testText, testImage, testUserID, testUserName, testAvatar)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if post == nil {
			t.Error("Expected post to be created, got nil")
		}
		if post.Title != testTitle {
			t.Errorf("Expected title %s, got %s", testTitle, post.Title)
		}
		if post.UserID != testUserID {
			t.Errorf("Expected userID %s, got %s", testUserID, post.UserID)
		}
	})

	// Test case: service error
	t.Run("Service Error", func(t *testing.T) {
		postService.MockError = mocks.ErrStorageError
		_, err := postService.CreatePost(ctx, testTitle, testText, testImage, testUserID, testUserName, testAvatar)
		if err != mocks.ErrStorageError {
			t.Errorf("Expected storage error, got %v", err)
		}
	})
}

func TestGetPost(t *testing.T) {
	// Setup
	postService := mocks.NewMockPostService()
	ctx := context.Background()

	// Create a test post
	testPost, _ := postService.CreatePost(ctx, "Test Post", "Content", nil, "user1", "User One", "avatar1")

	// Test case: get existing post
	t.Run("Get Existing Post", func(t *testing.T) {
		post, err := postService.GetPost(ctx, testPost.ID)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if post == nil {
			t.Error("Expected post to be found, got nil")
		}
		if post.ID != testPost.ID {
			t.Errorf("Expected post ID %s, got %s", testPost.ID, post.ID)
		}
	})

	// Test case: post not found
	t.Run("Post Not Found", func(t *testing.T) {
		post, err := postService.GetPost(ctx, "non-existent-id")
		if err != nil {
			t.Errorf("Expected no error for non-existent post, got %v", err)
		}
		if post != nil {
			t.Error("Expected nil for non-existent post")
		}
	})
}

func TestArchivePost(t *testing.T) {
	// Setup
	postService := mocks.NewMockPostService()
	ctx := context.Background()

	// Create a test post
	testPost, _ := postService.CreatePost(ctx, "Test Post", "Content", nil, "user1", "User One", "avatar1")

	// Test case: successful archive
	t.Run("Success", func(t *testing.T) {
		err := postService.ArchivePost(ctx, testPost.ID)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// Verify post is archived
		archived := postService.ArchivedPosts[testPost.ID]
		if !archived {
			t.Error("Expected post to be archived")
		}
	})

	// Test case: service error
	t.Run("Service Error", func(t *testing.T) {
		postService.MockError = mocks.ErrStorageError
		err := postService.ArchivePost(ctx, testPost.ID)
		if err != mocks.ErrStorageError {
			t.Errorf("Expected storage error, got %v", err)
		}
	})
}

func TestGetActivePosts(t *testing.T) {
	// Setup
	postService := mocks.NewMockPostService()
	ctx := context.Background()

	// Test case: get active posts
	t.Run("Success", func(t *testing.T) {
		// Create test posts (one active, one archived)
		activePost, err := postService.CreatePost(ctx, "Active Post", "Content", nil, "user1", "User One", "avatar1")
		if err != nil {
			t.Fatalf("Failed to create active post: %v", err)
		}

		archivedPost, err := postService.CreatePost(ctx, "Archived Post", "Content", nil, "user2", "User Two", "avatar2")
		if err != nil {
			t.Fatalf("Failed to create archived post: %v", err)
		}

		err = postService.ArchivePost(ctx, archivedPost.ID)
		if err != nil {
			t.Fatalf("Failed to archive post: %v", err)
		}

		posts, err := postService.GetActivePosts(ctx)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// Should only return active posts
		if len(posts) != 1 {
			t.Errorf("Expected 1 active post, got %d", len(posts))
			for _, p := range posts {
				t.Logf("Post ID: %s, Title: %s, Archived: %v", p.ID, p.Title, !p.ArchivedAt.IsZero())
			}
		}
		if len(posts) > 0 && posts[0].ID != activePost.ID {
			t.Errorf("Expected active post ID %s, got %s", activePost.ID, posts[0].ID)
		}
	})

	// Test case: service error
	t.Run("Service Error", func(t *testing.T) {
		postService.MockError = mocks.ErrStorageError
		_, err := postService.GetActivePosts(ctx)
		if err != mocks.ErrStorageError {
			t.Errorf("Expected storage error, got %v", err)
		}
	})
}

func TestDeletePost(t *testing.T) {
	// Setup
	postService := mocks.NewMockPostService()
	ctx := context.Background()

	// Create a test post
	testPost, _ := postService.CreatePost(ctx, "Test Post", "Content", nil, "user1", "User One", "avatar1")

	// Test case: successful deletion
	t.Run("Success", func(t *testing.T) {
		err := postService.DeletePost(ctx, testPost.ID)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		// Verify post is deleted
		deletedPost, _ := postService.GetPost(ctx, testPost.ID)
		if deletedPost != nil {
			t.Error("Expected post to be deleted")
		}
	})

	// Test case: service error
	t.Run("Service Error", func(t *testing.T) {
		postService.MockError = mocks.ErrStorageError
		err := postService.DeletePost(ctx, "any-id")
		if err != mocks.ErrStorageError {
			t.Errorf("Expected storage error, got %v", err)
		}
	})
}
