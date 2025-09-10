package handlers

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

type CommentData struct {
	CommentID  string `json:"comment_id"`
	Content    string `json:"content"`
	ImageLink  string `json:"image_link"`
	UserName   string `json:"user_name"`
	AvatarLink string `json:"avatar_link"`
	DataTime   string `json:"data_time"`
	ReplyToID  string `json:"reply_to_id"`
}
