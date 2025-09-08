package context

// ContextKey is a custom type for context keys to avoid collisions
type ContextKey string

// Context keys
const (
	UserIDKey     ContextKey = "userID"
	UserNameKey   ContextKey = "userName"
	UserAvatarKey ContextKey = "userAvatar"
	SessionIDKey  ContextKey = "sessionID"
)
