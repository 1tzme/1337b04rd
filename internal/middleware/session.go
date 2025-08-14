package middleware

import (
	"net/http"

	"1337b04rd/internal/ports"
)

// SessionMiddleware provides session management middleware
type SessionMiddleware struct {
	sessionService ports.SessionService
	userService    ports.UserService
}

// NewSessionMiddleware creates a new SessionMiddleware
func NewSessionMiddleware(sessionService ports.SessionService, userService ports.UserService) *SessionMiddleware {
	return &SessionMiddleware{
		sessionService: sessionService,
		userService:    userService,
	}
}

// Middleware handles session management
func (m *SessionMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Empty implementation
		next.ServeHTTP(w, r)
	})
}
