package handlers

import "time"

type CatalogData struct {
	Posts []*PostCardData `json:"posts"`
	Error string          `json:"error"`
}

type PostCardData struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	ImageLink     string `json:"image_link"`
	CommentsCount int    `json:"comments_count"`
}

type PostData struct {
	PostID        string         `json:"post_id"`
	Title         string         `json:"title"`
	Content       string         `json:"content"`
	ImageLink     string         `json:"image_link"`
	UserName      string         `json:"user_name"`
	UserAvatar    string         `json:"user_avatar"`
	DataTime      string         `json:"data_time"`
	Comments      []*CommentData `json:"comments"`
	Error         string         `json:"error"`
	CommentsError string         `json:"comments_error"`
}

type CreatePostData struct {
	Title        string `json:"title"`
	Content      string `json:"content"`
	Author       string `json:"author"`
	Error        string `json:"error"`
	TitleError   string `json:"title_error"`
	ContentError string `json:"content_error"`
}

type CommentData struct {
	CommentID  string `json:"comment_id"`
	Content    string `json:"content"`
	ImageLink  string `json:"image_link"`
	UserName   string `json:"user_name"`
	AvatarLink string `json:"avatar_link"`
	DataTime   string `json:"data_time"`
	ReplyToID  string `json:"reply_to_id"`
	ReplyDepth int    `json:"reply_depth"`
}

type ArchiveData struct {
	Posts []*ArchivedPostData `json:"posts"`
	Error string              `json:"error"`
}

type ArchivedPostData struct {
	ID         string         `json:"id"`
	Title      string         `json:"title"`
	UserName   string         `json:"user_name"`
	CreatedAt  time.Time      `json:"created_at"`
	ArchivedAt time.Time      `json:"archived_at"`
	Comments   []*CommentData `json:"comments"`
}

type ArchivedPostPageData struct {
	Post         *ArchivedPostDetail `json:"post"`
	Comments     []*CommentData      `json:"comments"`
	Error        string              `json:"error"`
	CommentError string              `json:"comment_error"`
}

type ArchivedPostDetail struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	ImageURL   string    `json:"image_url"`
	CreatedAt  time.Time `json:"created_at"`
	ArchivedAt time.Time `json:"archived_at"`
	UserName   string    `json:"user_name"`
	UserAvatar string    `json:"user_avatar"`
}

type ProfileData struct {
	UserName      string `json:"user_name"`
	AvatarURL     string `json:"avatar_url"`
	SessionID     string `json:"session_id"`
	PostsCount    int    `json:"posts_count"`
	CommentsCount int    `json:"comments_count"`
	TotalImages   int    `json:"total_images"`
	Error         string `json:"error"`
}
