package mocks

import (
	"context"

	"1337b04rd/internal/core/models"
)

// MockUserService is a mock implementation of port.UserService
type MockUserService struct {
	Users     map[string]*models.User
	MockError error
}

func NewMockUserService() *MockUserService {
	return &MockUserService{
		Users: make(map[string]*models.User),
	}
}

func (m *MockUserService) CreateUser(ctx context.Context) (*models.User, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	user := &models.User{
		ID:     "mock-user-id",
		Name:   "Mock User",
		Avatar: "mock-avatar",
	}
	m.Users[user.ID] = user
	return user, nil
}

func (m *MockUserService) GetUser(ctx context.Context, id string) (*models.User, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	user, exists := m.Users[id]
	if !exists {
		return nil, nil
	}
	return user, nil
}

func (m *MockUserService) UpdateUserName(ctx context.Context, id string, name string) error {
	if m.MockError != nil {
		return m.MockError
	}
	user, exists := m.Users[id]
	if !exists {
		return nil
	}
	user.Name = name
	return nil
}
