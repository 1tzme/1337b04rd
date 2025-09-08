package middleware

import (
	"context"
	"log"
	"net/http"

	appctx "1337b04rd/internal/core/context"
	ports "1337b04rd/internal/port"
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
		// Get session cookie
		cookie, err := r.Cookie("session")
		
		var userID, userName, userAvatar, sessionID string
		
		if err == nil && cookie.Value != "" {
			// If there's a session cookie, try to get the session
			sessionID = cookie.Value
			
			// Try to get the existing session
			session, err := m.sessionService.GetSession(r.Context(), sessionID)
			if err != nil {
				log.Printf("Error getting session: %v", err)
			}
			
			if session != nil {
				// Session exists and is valid
				userID = session.UserID
				userName = session.UserName
				userAvatar = session.Avatar
			} else {
				// Invalid or expired session, create a new user and session
				user, err := m.userService.CreateUser(r.Context())
				if err != nil {
					log.Printf("Error creating user: %v", err)
					// Fallback to mock data if there's an error
					userID = "user-1234"
					userName = "Rick Sanchez"
					userAvatar = "https://rickandmortyapi.com/api/character/avatar/1.jpeg"
					sessionID = "session-5678"
				} else {
					userID = user.ID
					userName = user.Name
					userAvatar = user.Avatar
					
					// Create a new session
					session, err := m.sessionService.CreateSession(r.Context(), user.ID)
					if err != nil {
						log.Printf("Error creating session: %v", err)
						sessionID = "session-5678" // Fallback
					} else {
						sessionID = session.ID
					}
				}
				
				// Set a session cookie
				http.SetCookie(w, &http.Cookie{
					Name:     "session",
					Value:    sessionID,
					Path:     "/",
					MaxAge:   86400 * 30, // 30 days
					HttpOnly: true,
					Secure:   r.TLS != nil,
					SameSite: http.SameSiteLaxMode,
				})
			}
		} else {
			// If there's no session cookie, create a new user and session
			user, err := m.userService.CreateUser(r.Context())
			if err != nil {
				log.Printf("Error creating user: %v", err)
				// Fallback to mock data if there's an error
				userID = "user-1234"
				userName = "Rick Sanchez"
				userAvatar = "https://rickandmortyapi.com/api/character/avatar/1.jpeg"
				sessionID = "session-5678"
			} else {
				userID = user.ID
				userName = user.Name
				userAvatar = user.Avatar
				
				// Create a new session
				session, err := m.sessionService.CreateSession(r.Context(), user.ID)
				if err != nil {
					log.Printf("Error creating session: %v", err)
					sessionID = "session-5678" // Fallback
				} else {
					sessionID = session.ID
				}
			}
			
			// Set a session cookie
			http.SetCookie(w, &http.Cookie{
				Name:     "session",
				Value:    sessionID,
				Path:     "/",
				MaxAge:   86400 * 30, // 30 days
				HttpOnly: true,
				Secure:   r.TLS != nil,
				SameSite: http.SameSiteLaxMode,
			})
		}
		
		// Add user data to context
		ctx := r.Context()
		ctx = context.WithValue(ctx, appctx.UserIDKey, userID)
		ctx = context.WithValue(ctx, appctx.UserNameKey, userName)
		ctx = context.WithValue(ctx, appctx.UserAvatarKey, userAvatar)
		ctx = context.WithValue(ctx, appctx.SessionIDKey, sessionID)
		
		// Continue with the updated context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
