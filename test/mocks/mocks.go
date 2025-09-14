package mocks

import (
	"context"
	"errors"
	"io"
	"time"

	"1337b04rd/internal/core/models"
)

// Repository is a mock implementation of port.Repository
type Repository struct {
	users    map[string]*models.User
	posts    map[string]*models.Post
	comments map[string]*models.Comment
	sessions map[string]*models.Session
}

func NewRepository() *Repository {
	return &Repository{
		users:    make(map[string]*models.User),
		posts:    make(map[string]*models.Post),
		comments: make(map[string]*models.Comment),
		sessions: make(map[string]*models.Session),
	}
}

var (
	ErrNotFound       = errors.New("not found")
	ErrInvalidData    = errors.New("invalid data")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrInvalidSession = errors.New("invalid session")
	ErrUserExists     = errors.New("user already exists")
	ErrStorageError   = errors.New("storage error")
)

// Post operations
func (r *Repository) CreatePost(ctx context.Context, post *models.Post) error {
	r.posts[post.ID] = post
	return nil
}

func (r *Repository) GetPost(ctx context.Context, id string) (*models.Post, error) {
	post, ok := r.posts[id]
	if !ok {
		return nil, ErrNotFound
	}
	return post, nil
}

func (r *Repository) GetPosts(ctx context.Context, archived bool) ([]*models.Post, error) {
	var result []*models.Post
	for _, p := range r.posts {
		if !p.ArchivedAt.IsZero() == archived {
			result = append(result, p)
		}
	}
	return result, nil
}

func (r *Repository) ArchivePost(ctx context.Context, id string) error {
	post, ok := r.posts[id]
	if !ok {
		return ErrNotFound
	}
	post.ArchivedAt = time.Now()
	return nil
}

func (r *Repository) DeletePost(ctx context.Context, id string) error {
	if _, ok := r.posts[id]; !ok {
		return ErrNotFound
	}
	delete(r.posts, id)
	return nil
}

func (r *Repository) GetPostsByUserID(ctx context.Context, userID string) ([]*models.Post, error) {
	var result []*models.Post
	for _, p := range r.posts {
		if p.UserID == userID {
			result = append(result, p)
		}
	}
	return result, nil
}

// Comment operations
func (r *Repository) CreateComment(ctx context.Context, comment *models.Comment) error {
	r.comments[comment.ID] = comment
	return nil
}

func (r *Repository) GetComment(ctx context.Context, id string) (*models.Comment, error) {
	comment, ok := r.comments[id]
	if !ok {
		return nil, ErrNotFound
	}
	return comment, nil
}

func (r *Repository) GetCommentsByPostID(ctx context.Context, postID string) ([]*models.Comment, error) {
	var result []*models.Comment
	for _, c := range r.comments {
		if c.PostID == postID {
			result = append(result, c)
		}
	}
	return result, nil
}

func (r *Repository) GetCommentsByUserID(ctx context.Context, userID string) ([]*models.Comment, error) {
	var result []*models.Comment
	for _, c := range r.comments {
		if c.UserID == userID {
			result = append(result, c)
		}
	}
	return result, nil
}

func (r *Repository) DeleteCommentsByPostID(ctx context.Context, postID string) error {
	for id, c := range r.comments {
		if c.PostID == postID {
			delete(r.comments, id)
		}
	}
	return nil
}

// Session operations
func (r *Repository) CreateSession(ctx context.Context, session *models.Session) error {
	user, ok := r.users[session.UserID]
	if !ok {
		return ErrNotFound
	}
	user.Sessions = append(user.Sessions, *session)
	return nil
}

func (r *Repository) GetSession(ctx context.Context, id string) (*models.Session, error) {
	for _, u := range r.users {
		for _, s := range u.Sessions {
			if s.ID == id {
				return &s, nil
			}
		}
	}
	return nil, ErrNotFound
}

func (r *Repository) UpdateSession(ctx context.Context, session *models.Session) error {
	user, ok := r.users[session.UserID]
	if !ok {
		return ErrNotFound
	}
	for i, s := range user.Sessions {
		if s.ID == session.ID {
			user.Sessions[i] = *session
			return nil
		}
	}
	return ErrNotFound
}

func (r *Repository) DeleteSession(ctx context.Context, id string) error {
	for _, u := range r.users {
		for i, s := range u.Sessions {
			if s.ID == id {
				u.Sessions = append(u.Sessions[:i], u.Sessions[i+1:]...)
				return nil
			}
		}
	}
	return ErrNotFound
}

// User operations
func (r *Repository) CreateUser(ctx context.Context, user *models.User) error {
	r.users[user.ID] = user
	return nil
}

func (r *Repository) GetUser(ctx context.Context, id string) (*models.User, error) {
	user, ok := r.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	return user, nil
}

func (r *Repository) GetUserByName(ctx context.Context, name string) (*models.User, error) {
	for _, user := range r.users {
		if user.Name == name {
			return user, nil
		}
	}
	return nil, ErrNotFound
}

func (r *Repository) UpdateSessionsUserName(ctx context.Context, userID, newName string) error {
	user, ok := r.users[userID]
	if !ok {
		return ErrNotFound
	}
	for i := range user.Sessions {
		user.Sessions[i].UserName = newName
	}
	return nil
}

func (r *Repository) UpdateUserName(ctx context.Context, userID, newName string) error {
	user, ok := r.users[userID]
	if !ok {
		return ErrNotFound
	}
	user.Name = newName
	return nil
}

func (r *Repository) UpdateUserAvatar(ctx context.Context, userID, avatar string) error {
	user, ok := r.users[userID]
	if !ok {
		return ErrNotFound
	}
	user.Avatar = avatar
	return nil
}

func (r *Repository) UpdatePostsUserName(ctx context.Context, userID, newName string) error {
	for _, post := range r.posts {
		if post.UserID == userID {
			post.UserName = newName
		}
	}
	return nil
}

func (r *Repository) UpdateCommentsUserName(ctx context.Context, userID, newName string) error {
	for _, comment := range r.comments {
		if comment.UserID == userID {
			comment.UserName = newName
		}
	}
	return nil
}

func (r *Repository) UpdateUser(ctx context.Context, user *models.User) error {
	if _, ok := r.users[user.ID]; !ok {
		return ErrNotFound
	}
	r.users[user.ID] = user
	return nil
}

// PostService is a mock implementation of port.PostService
type PostService struct {
	posts map[string]*models.Post
}

func NewPostService() *PostService {
	return &PostService{
		posts: make(map[string]*models.Post),
	}
}

func (s *PostService) CreatePost(ctx context.Context, title, text string, image io.Reader, userID, userName, avatar string) (*models.Post, error) {
	post := &models.Post{
		ID:        "post-" + title,
		Title:     title,
		Text:      text,
		UserID:    userID,
		UserName:  userName,
		Avatar:    avatar,
		CreatedAt: time.Now(),
	}
	s.posts[post.ID] = post
	return post, nil
}

func (s *PostService) GetPost(ctx context.Context, id string) (*models.Post, error) {
	post, ok := s.posts[id]
	if !ok {
		return nil, ErrNotFound
	}
	return post, nil
}

func (s *PostService) GetActivePosts(ctx context.Context) ([]*models.Post, error) {
	var result []*models.Post
	for _, p := range s.posts {
		if p.ArchivedAt.IsZero() {
			result = append(result, p)
		}
	}
	return result, nil
}

func (s *PostService) GetAllPosts(ctx context.Context) ([]*models.Post, error) {
	var posts []*models.Post
	for _, p := range s.posts {
		posts = append(posts, p)
	}
	return posts, nil
}

func (s *PostService) GetPostsByUserID(ctx context.Context, userID string) ([]*models.Post, error) {
	var result []*models.Post
	for _, p := range s.posts {
		if p.UserID == userID {
			result = append(result, p)
		}
	}
	return result, nil
}

func (s *PostService) ArchivePost(ctx context.Context, id string) error {
	post, ok := s.posts[id]
	if !ok {
		return ErrNotFound
	}
	post.ArchivedAt = time.Now()
	return nil
}

func (s *PostService) DeletePost(ctx context.Context, id string) error {
	if _, ok := s.posts[id]; !ok {
		return ErrNotFound
	}
	delete(s.posts, id)
	return nil
}

// Helper methods for testing
func (r *Repository) AddUsers(users []*models.User) {
	for _, u := range users {
		r.users[u.ID] = u
	}
}

func (r *Repository) AddPosts(posts []*models.Post) {
	for _, p := range posts {
		r.posts[p.ID] = p
	}
}

func (r *Repository) AddComments(comments []*models.Comment) {
	for _, c := range comments {
		r.comments[c.ID] = c
	}
}

func (s *PostService) AddPosts(posts []*models.Post) {
	for _, p := range posts {
		s.posts[p.ID] = p
	}
}
