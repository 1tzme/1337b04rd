package mocks

import (
	"context"
	"io"
	"time"

	"1337b04rd/internal/core/models"
)

// MockPostService is a mock implementation of port.PostService
type MockPostService struct {
	Posts         map[string]*models.Post
	ArchivedPosts map[string]bool
	MockError     error
}

func NewMockPostService() *MockPostService {
	return &MockPostService{
		Posts:         make(map[string]*models.Post),
		ArchivedPosts: make(map[string]bool),
	}
}

func (m *MockPostService) CreatePost(ctx context.Context, title, text string, image io.Reader, userID, userName, avatar string) (*models.Post, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	post := &models.Post{
		ID:        "mock-post-id",
		Title:     title,
		Text:      text,
		UserID:    userID,
		UserName:  userName,
		Avatar:    avatar,
		CreatedAt: time.Now(),
	}
	m.Posts[post.ID] = post
	return post, nil
}

func (m *MockPostService) GetPost(ctx context.Context, id string) (*models.Post, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	post, exists := m.Posts[id]
	if !exists {
		return nil, nil
	}
	return post, nil
}

func (m *MockPostService) GetActivePosts(ctx context.Context) ([]*models.Post, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	var activePosts []*models.Post
	for _, post := range m.Posts {
		if post.ArchivedAt.IsZero() {
			activePosts = append(activePosts, post)
		}
	}
	return activePosts, nil
}

func (m *MockPostService) ArchivePost(ctx context.Context, id string) error {
	if m.MockError != nil {
		return m.MockError
	}
	m.ArchivedPosts[id] = true
	if post, exists := m.Posts[id]; exists {
		post.ArchivedAt = time.Now()
	}
	return nil
}

func (m *MockPostService) DeletePost(ctx context.Context, id string) error {
	if m.MockError != nil {
		return m.MockError
	}
	delete(m.Posts, id)
	return nil
}

func (m *MockPostService) GetAllPosts(ctx context.Context) ([]*models.Post, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	var allPosts []*models.Post
	for _, post := range m.Posts {
		allPosts = append(allPosts, post)
	}
	return allPosts, nil
}
