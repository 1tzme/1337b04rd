package models

import (
	"time"
)

// Post represents a post in the 1337b04rd imageboard
type Post struct {
	ID         string
	Title      string
	Text       string
	ImagePath  string
	UserID     string
	UserName   string
	Avatar     string
	CreatedAt  time.Time
	ArchivedAt time.Time
}

// Comment represents a comment on a post or another comment
type Comment struct {
	ID         string
	PostID     string
	ReplyToID  string
	Text       string
	ImagePath  string
	UserID     string
	UserName   string
	Avatar     string
	CreatedAt  time.Time
	ReplyDepth int
}

// Session represents a user session
type Session struct {
	ID        string
	UserID    string
	UserName  string
	Avatar    string
	ExpiresAt time.Time
}

// User represents a user in the system (identified by cookie)
type User struct {
	ID       string
	Name     string
	Avatar   string
	Sessions []Session
}
