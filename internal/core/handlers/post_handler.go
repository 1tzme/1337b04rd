package handlers

import (
	"bytes"
	"html/template"
	"io"
	"net/http"
	"strings"
	"time"

	appctx "1337b04rd/internal/core/context"
	"1337b04rd/internal/core/models"
	ports "1337b04rd/internal/port"
)

// PostHandler handles HTTP requests related to posts
type PostHandler struct {
	postService    ports.PostService
	commentService ports.CommentService
	templates      *template.Template
}

// NewPostHandler creates a new PostHandler
func NewPostHandler(postService ports.PostService, commentService ports.CommentService, templates *template.Template) *PostHandler {
	return &PostHandler{
		postService:    postService,
		commentService: commentService,
		templates:      templates,
	}
}

// PostViewModel combines a Post with its Comments for view rendering
type PostViewModel struct {
	ID         string
	Title      string
	Content    string
	Image      string
	Author     string
	CreatedAt  time.Time
	ArchivedAt time.Time
	Comments   []CommentViewModel
}

// CommentViewModel represents a comment for view rendering
type CommentViewModel struct {
	ID        string
	Content   string
	Image     string
	Author    string
	CreatedAt time.Time
}

// GetCatalog handles GET requests to the catalog page
func (h *PostHandler) GetCatalog(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	posts, err := h.postService.GetActivePosts(ctx)
	if err != nil {
		h.renderError(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}

	viewModels := make([]PostViewModel, 0, len(posts))
	for _, post := range posts {
		comments, err := h.commentService.GetCommentsByPostID(ctx, post.ID)
		if err != nil {
			h.renderError(w, "Failed to load comments", http.StatusInternalServerError)
			return
		}

		viewModels = append(viewModels, h.convertToPostViewModel(post, comments))
	}

	data := map[string]interface{}{
		"Posts": viewModels,
	}

	err = h.templates.ExecuteTemplate(w, "catalog.html", data)
	if err != nil {
		h.renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// GetArchive handles GET requests to the archive page
func (h *PostHandler) GetArchive(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Since there's no GetArchivedPosts method, we'll get all posts and filter
	posts, err := h.postService.GetAllPosts(ctx)
	if err != nil {
		h.renderError(w, "Failed to load archived posts", http.StatusInternalServerError)
		return
	}

	// Filter archived posts
	archivedPosts := make([]*models.Post, 0)
	for _, post := range posts {
		if !post.ArchivedAt.IsZero() {
			archivedPosts = append(archivedPosts, post)
		}
	}

	viewModels := make([]PostViewModel, 0, len(archivedPosts))
	for _, post := range archivedPosts {
		comments, err := h.commentService.GetCommentsByPostID(ctx, post.ID)
		if err != nil {
			h.renderError(w, "Failed to load comments", http.StatusInternalServerError)
			return
		}

		viewModels = append(viewModels, h.convertToPostViewModel(post, comments))
	}

	data := map[string]interface{}{
		"Posts": viewModels,
	}

	err = h.templates.ExecuteTemplate(w, "archive.html", data)
	if err != nil {
		h.renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// GetPost handles GET requests to view a post
func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/post/")
	if id == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	ctx := r.Context()

	post, err := h.postService.GetPost(ctx, id)
	if err != nil {
		h.renderError(w, "Post not found", http.StatusNotFound)
		return
	}

	// Check if post is archived
	if !post.ArchivedAt.IsZero() {
		http.Redirect(w, r, "/archived-post/"+id, http.StatusSeeOther)
		return
	}

	comments, err := h.commentService.GetCommentsByPostID(ctx, id)
	if err != nil {
		h.renderError(w, "Failed to load comments", http.StatusInternalServerError)
		return
	}

	viewModel := h.convertToPostViewModel(post, comments)

	data := map[string]interface{}{
		"Post": viewModel,
	}

	err = h.templates.ExecuteTemplate(w, "post.html", data)
	if err != nil {
		h.renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// GetArchivedPost handles GET requests to view an archived post
func (h *PostHandler) GetArchivedPost(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/archived-post/")
	if id == "" {
		http.Redirect(w, r, "/archive", http.StatusSeeOther)
		return
	}

	ctx := r.Context()

	post, err := h.postService.GetPost(ctx, id)
	if err != nil {
		h.renderError(w, "Archived post not found", http.StatusNotFound)
		return
	}

	// Check if post is not archived
	if post.ArchivedAt.IsZero() {
		http.Redirect(w, r, "/post/"+id, http.StatusSeeOther)
		return
	}

	comments, err := h.commentService.GetCommentsByPostID(ctx, id)
	if err != nil {
		h.renderError(w, "Failed to load comments", http.StatusInternalServerError)
		return
	}

	viewModel := h.convertToPostViewModel(post, comments)

	data := map[string]interface{}{
		"Post": viewModel,
	}

	err = h.templates.ExecuteTemplate(w, "archive-post.html", data)
	if err != nil {
		h.renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// GetCreatePostPage handles GET requests to the create post page
func (h *PostHandler) GetCreatePostPage(w http.ResponseWriter, r *http.Request) {
	err := h.templates.ExecuteTemplate(w, "create-post.html", nil)
	if err != nil {
		h.renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// CreatePost handles POST requests to create a post
func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.renderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()

	// Parse form data
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		h.renderError(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	author := r.FormValue("author")

	if title == "" || content == "" {
		h.renderError(w, "Title and content are required", http.StatusBadRequest)
		return
	}

	if author == "" {
		author = "Anonymous"
	}

	// Handle image upload
	var imageData io.Reader
	file, _, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		// Read file data into memory
		data, err := io.ReadAll(file)
		if err != nil {
			h.renderError(w, "Failed to read image data", http.StatusInternalServerError)
			return
		}
		imageData = bytes.NewReader(data)
	}

	// Create the post
	post, err := h.postService.CreatePost(ctx, title, content, imageData, "", author, "")
	if err != nil {
		h.renderError(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	// Redirect to the new post
	http.Redirect(w, r, "/post/"+post.ID, http.StatusSeeOther)
}

// CreateComment handles POST requests to create a comment
func (h *PostHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.renderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()

	// Parse form data
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		h.renderError(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	postID := r.FormValue("post_id")
	content := r.FormValue("content")
	author := r.FormValue("author")

	if postID == "" || content == "" {
		h.renderError(w, "Post ID and content are required", http.StatusBadRequest)
		return
	}

	if author == "" {
		author = "Anonymous"
	}

	// Check if post exists and is not archived
	post, err := h.postService.GetPost(ctx, postID)
	if err != nil {
		h.renderError(w, "Post not found", http.StatusNotFound)
		return
	}

	if !post.ArchivedAt.IsZero() {
		h.renderError(w, "Cannot comment on archived posts", http.StatusBadRequest)
		return
	}

	// Handle image upload
	var imageData io.Reader
	file, _, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		// Read file data into memory
		data, err := io.ReadAll(file)
		if err != nil {
			h.renderError(w, "Failed to read image data", http.StatusInternalServerError)
			return
		}
		imageData = bytes.NewReader(data)
	}

	// Create the comment
	_, err = h.commentService.CreateComment(ctx, postID, "", content, imageData, "", author, "")
	if err != nil {
		h.renderError(w, "Failed to create comment", http.StatusInternalServerError)
		return
	}

	// Redirect back to the post
	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}

// Helper methods

// renderError renders an error page with the given message
func (h *PostHandler) renderError(w http.ResponseWriter, message string, status int) {
	w.WriteHeader(status)
	err := h.templates.ExecuteTemplate(w, "error.html", map[string]interface{}{
		"ErrorMessage": message,
	})
	if err != nil {
		// If template rendering fails during error handling, fall back to simple text
		http.Error(w, message, status)
	}
}

// GetProfilePage handles GET requests to the user profile page
func (h *PostHandler) GetProfilePage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	// Extract user data from the session context using the context keys
	userID, ok := ctx.Value(appctx.UserIDKey).(string)
	if !ok || userID == "" {
		// Redirect to login or handle unauthorized access
		h.renderError(w, "User not authenticated", http.StatusUnauthorized)
		return
	}
	
	// Get user profile data from context
	userName, _ := ctx.Value(appctx.UserNameKey).(string)
	avatarURL, _ := ctx.Value(appctx.UserAvatarKey).(string)
	
	// Get user's posts using the efficient method
	userPosts, err := h.postService.GetPostsByUserID(ctx, userID)
	if err != nil {
		h.renderError(w, "Failed to load user posts", http.StatusInternalServerError)
		return
	}
	
	// Get user's comments using the efficient method
	userComments, err := h.commentService.GetCommentsByUserID(ctx, userID)
	if err != nil {
		h.renderError(w, "Failed to load user comments", http.StatusInternalServerError)
		return
	}
	
	// Calculate stats
	postsCount := len(userPosts)
	commentsCount := len(userComments)
	
	// Count images
	imagesCount := 0
	for _, post := range userPosts {
		if post.ImagePath != "" {
			imagesCount++
		}
	}
	for _, comment := range userComments {
		if comment.ImagePath != "" {
			imagesCount++
		}
	}
	
	// Format data for the template
	data := map[string]interface{}{
		"UserID":        userID,
		"UserName":      userName,
		"AvatarURL":     avatarURL,
		"JoinedDate":    time.Now().Add(-time.Duration(24*postsCount) * time.Hour).Format("Jan 02, 2006"), // Mock joined date
		"SessionID":     ctx.Value(appctx.SessionIDKey),
		"PostsCount":    postsCount,
		"CommentsCount": commentsCount,
		"TotalImages":   imagesCount,
		"RecentPosts":   limitPosts(userPosts, 5),
		"RecentComments": limitComments(userComments, 5),
	}
	
	err = h.templates.ExecuteTemplate(w, "profile.html", data)
	if err != nil {
		h.renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// limitPosts returns a slice with at most n posts, sorted by creation time (newest first)
func limitPosts(posts []*models.Post, n int) []*models.Post {
	// Sort by creation time (newest first)
	// This is a simple implementation; in a real app, you'd use a proper sorting algorithm
	result := make([]*models.Post, len(posts))
	copy(result, posts)
	
	// Simple bubble sort for demonstration
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[i].CreatedAt.Before(result[j].CreatedAt) {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	
	// Limit to n posts
	if len(result) > n {
		result = result[:n]
	}
	
	return result
}

// limitComments returns a slice with at most n comments, sorted by creation time (newest first)
func limitComments(comments []*models.Comment, n int) []*models.Comment {
	// Sort by creation time (newest first)
	result := make([]*models.Comment, len(comments))
	copy(result, comments)
	
	// Simple bubble sort for demonstration
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[i].CreatedAt.Before(result[j].CreatedAt) {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	
	// Limit to n comments
	if len(result) > n {
		result = result[:n]
	}
	
	return result
}

// convertToPostViewModel converts a post and its comments to a view model
func (h *PostHandler) convertToPostViewModel(post *models.Post, comments []*models.Comment) PostViewModel {
	commentViewModels := make([]CommentViewModel, 0, len(comments))
	for _, comment := range comments {
		commentViewModels = append(commentViewModels, CommentViewModel{
			ID:        comment.ID,
			Content:   comment.Text,
			Image:     comment.ImagePath,
			Author:    comment.UserName,
			CreatedAt: comment.CreatedAt,
		})
	}

	return PostViewModel{
		ID:         post.ID,
		Title:      post.Title,
		Content:    post.Text,
		Image:      post.ImagePath,
		Author:     post.UserName,
		CreatedAt:  post.CreatedAt,
		ArchivedAt: post.ArchivedAt,
		Comments:   commentViewModels,
	}
}

// // generateID generates a simple ID for posts, comments, etc.
// func generateID() string {
// 	return fmt.Sprintf("%d", time.Now().UnixNano())
// }
