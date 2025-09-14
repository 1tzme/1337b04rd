package mocks

import (
	"context"
	"io"
	"time"

	"1337b04rd/internal/core/models"
)

// MockRepository is a mock implementation of port.Repository
type MockRepository struct {
	Users     map[string]*models.User
	Posts     map[string]*models.Post
	Comments  map[string]*models.Comment
	Sessions  map[string]*models.Session
	MockError error
}

func NewMockRepository() *MockRepository {
	return &MockRepository{
		Users:    make(map[string]*models.User),
		Posts:    make(map[string]*models.Post),
		Comments: make(map[string]*models.Comment),
		Sessions: make(map[string]*models.Session),
	}
}

func (m *MockRepository) CreateUser(ctx context.Context, user *models.User) error {
	if m.MockError != nil {
		return m.MockError
	}
	m.Users[user.ID] = user
	return nil
}

func (m *MockRepository) GetUser(ctx context.Context, id string) (*models.User, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	user, exists := m.Users[id]
	if !exists {
		return nil, nil
	}
	return user, nil
}

func (m *MockRepository) UpdateUser(ctx context.Context, user *models.User) error {
	if m.MockError != nil {
		return m.MockError
	}
	m.Users[user.ID] = user
	return nil
}

func (m *MockRepository) UpdatePostsUserName(ctx context.Context, userID string, newName string) error {
	if m.MockError != nil {
		return m.MockError
	}
	for _, post := range m.Posts {
		if post.UserID == userID {
			post.UserName = newName
		}
	}
	return nil
}

func (m *MockRepository) UpdateCommentsUserName(ctx context.Context, userID string, newName string) error {
	if m.MockError != nil {
		return m.MockError
	}
	for _, comment := range m.Comments {
		if comment.UserID == userID {
			comment.UserName = newName
		}
	}
	return nil
}

func (m *MockRepository) UpdateSessionsUserName(ctx context.Context, userID string, newName string) error {
	if m.MockError != nil {
		return m.MockError
	}
	for _, session := range m.Sessions {
		if session.UserID == userID {
			session.UserName = newName
		}
	}
	return nil
}

func (m *MockRepository) CreateSession(ctx context.Context, session *models.Session) error {
	if m.MockError != nil {
		return m.MockError
	}
	m.Sessions[session.ID] = session
	return nil
}

func (m *MockRepository) GetSession(ctx context.Context, id string) (*models.Session, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	session, exists := m.Sessions[id]
	if !exists {
		return nil, nil
	}
	return session, nil
}

func (m *MockRepository) DeleteSession(ctx context.Context, id string) error {
	if m.MockError != nil {
		return m.MockError
	}
	delete(m.Sessions, id)
	return nil
}

func (m *MockRepository) CreatePost(ctx context.Context, post *models.Post) error {
	if m.MockError != nil {
		return m.MockError
	}
	m.Posts[post.ID] = post
	return nil
}

func (m *MockRepository) GetPost(ctx context.Context, id string) (*models.Post, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	post, exists := m.Posts[id]
	if !exists {
		return nil, nil
	}
	return post, nil
}

func (m *MockRepository) GetPosts(ctx context.Context, archived bool) ([]*models.Post, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	var posts []*models.Post
	for _, post := range m.Posts {
		if archived == !post.ArchivedAt.IsZero() {
			posts = append(posts, post)
		}
	}
	return posts, nil
}

func (m *MockRepository) ArchivePost(ctx context.Context, id string) error {
	if m.MockError != nil {
		return m.MockError
	}
	post, exists := m.Posts[id]
	if !exists {
		return nil
	}
	post.ArchivedAt = time.Now()
	return nil
}

func (m *MockRepository) DeletePost(ctx context.Context, id string) error {
	if m.MockError != nil {
		return m.MockError
	}
	delete(m.Posts, id)
	return nil
}

func (m *MockRepository) CreateComment(ctx context.Context, comment *models.Comment) error {
	if m.MockError != nil {
		return m.MockError
	}
	m.Comments[comment.ID] = comment
	return nil
}

func (m *MockRepository) GetComment(ctx context.Context, id string) (*models.Comment, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	comment, exists := m.Comments[id]
	if !exists {
		return nil, nil
	}
	return comment, nil
}

func (m *MockRepository) GetCommentsByPostID(ctx context.Context, postID string) ([]*models.Comment, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	var comments []*models.Comment
	for _, comment := range m.Comments {
		if comment.PostID == postID {
			comments = append(comments, comment)
		}
	}
	return comments, nil
}

func (m *MockRepository) DeleteCommentsByPostID(ctx context.Context, postID string) error {
	if m.MockError != nil {
		return m.MockError
	}
	for id, comment := range m.Comments {
		if comment.PostID == postID {
			delete(m.Comments, id)
		}
	}
	return nil
}

// MockStorage is a mock implementation of port.Storage
type MockStorage struct {
	Files     map[string][]byte
	MockError error
}

func NewMockStorage() *MockStorage {
	return &MockStorage{
		Files: make(map[string][]byte),
	}
}

func (m *MockStorage) UploadFile(ctx context.Context, key string, data io.Reader) (string, error) {
	if m.MockError != nil {
		return "", m.MockError
	}
	content, err := io.ReadAll(data)
	if err != nil {
		return "", err
	}
	m.Files[key] = content
	return key, nil
}

func (m *MockStorage) DeleteFile(ctx context.Context, bucket, key string) error {
	if m.MockError != nil {
		return m.MockError
	}
	delete(m.Files, key)
	return nil
}

// MockAPIClient is a mock implementation of port.APIClient
type MockAPIClient struct {
	Characters map[int]map[string]interface{}
	MockError  error
}

func NewMockAPIClient() *MockAPIClient {
	return &MockAPIClient{
		Characters: make(map[int]map[string]interface{}),
	}
}

func (m *MockAPIClient) GetCharacter(ctx context.Context, id int) (map[string]interface{}, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	char, exists := m.Characters[id]
	if !exists {
		return map[string]interface{}{
			"name":  "Mock Character",
			"image": "mock-image-url",
		}, nil
	}
	return char, nil
}
