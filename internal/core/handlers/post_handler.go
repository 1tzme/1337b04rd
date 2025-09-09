package handlers

import (
	"bytes"
	"encoding/json"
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
		// Instead of a full error page, show the catalog with an error message
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Failed to load posts", http.StatusInternalServerError)
		} else {
			data := map[string]interface{}{
				"Error": "We're experiencing technical difficulties loading posts. Please try again later.",
				"Posts": []PostViewModel{}, // Empty array
			}
			h.templates.ExecuteTemplate(w, "catalog.html", data)
		}
		return
	}

	viewModels := make([]PostViewModel, 0, len(posts))
	for _, post := range posts {
		comments, err := h.commentService.GetCommentsByPostID(ctx, post.ID)
		if err != nil {
			// If we can't load comments for a post, just show the post without comments
			viewModels = append(viewModels, h.convertToPostViewModel(post, nil))
			continue
		}

		viewModels = append(viewModels, h.convertToPostViewModel(post, comments))
	}

	data := map[string]interface{}{
		"Posts": viewModels,
	}

	err = h.templates.ExecuteTemplate(w, "catalog.html", data)
	if err != nil {
		// This is a catastrophic error - template rendering failed
		h.renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// GetArchive handles GET requests to the archive page
func (h *PostHandler) GetArchive(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	data := map[string]interface{}{}

	// Since there's no GetArchivedPosts method, we'll get all posts and filter
	posts, err := h.postService.GetAllPosts(ctx)
	if err != nil {
		data["Error"] = "Failed to load archived posts"
		h.templates.ExecuteTemplate(w, "archive.html", data)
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
			// Continue with partial data and add a warning
			data["Error"] = "Some comments could not be loaded"
		}

		viewModels = append(viewModels, h.convertToPostViewModel(post, comments))
	}

	data["Posts"] = viewModels

	err = h.templates.ExecuteTemplate(w, "archive.html", data)
	if err != nil {
		h.renderError(w, "Failed to render archive page", http.StatusInternalServerError)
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
		// Check if this is an AJAX request
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Post not found", http.StatusNotFound)
			return
		}

		// For regular requests, show a user-friendly error page
		// with links to other content
		data := map[string]interface{}{
			"Error":           "The post you're looking for couldn't be found",
			"Suggestion":      "It may have been removed or archived",
			"ShowHomeLink":    true,
			"ShowArchiveLink": true,
		}
		h.templates.ExecuteTemplate(w, "catalog.html", data)
		return
	}

	// Check if post is archived
	if !post.ArchivedAt.IsZero() {
		http.Redirect(w, r, "/archived-post/"+id, http.StatusSeeOther)
		return
	}

	comments, err := h.commentService.GetCommentsByPostID(ctx, id)
	if err != nil {
		// Instead of full error page, show the post but with a message about comments
		viewModel := h.convertToPostViewModel(post, nil) // No comments
		data := map[string]interface{}{
			"Post":          viewModel,
			"CommentsError": "Unable to load comments at this time. Please try again later.",
		}
		h.templates.ExecuteTemplate(w, "post.html", data)
		return
	}

	viewModel := h.convertToPostViewModel(post, comments)

	data := map[string]interface{}{
		"Post": viewModel,
	}

	err = h.templates.ExecuteTemplate(w, "post.html", data)
	if err != nil {
		// This is a truly catastrophic error, as we can't render the template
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
	data := map[string]interface{}{}

	post, err := h.postService.GetPost(ctx, id)
	if err != nil {
		data["Error"] = "Archived post not found"
		h.templates.ExecuteTemplate(w, "archive-post.html", data)
		return
	}

	// Check if post is not archived
	if post.ArchivedAt.IsZero() {
		http.Redirect(w, r, "/post/"+id, http.StatusSeeOther)
		return
	}

	comments, err := h.commentService.GetCommentsByPostID(ctx, id)
	if err != nil {
		// We have the post but couldn't load comments
		// Continue showing post but add error for comments
		data["CommentError"] = "Failed to load comments"
	}

	viewModel := h.convertToPostViewModel(post, comments)

	data["Post"] = viewModel
	data["Comments"] = viewModel.Comments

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
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Method not allowed", http.StatusMethodNotAllowed)
		} else {
			h.renderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	ctx := r.Context()

	// Parse form data
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Failed to parse form", http.StatusBadRequest)
		} else {
			h.renderFormError(w, r, "create-post.html", "Failed to parse form data. Please try again.", nil)
		}
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	author := r.FormValue("author")

	// Validate inputs
	formErrors := make(map[string]string)
	if title == "" {
		formErrors["titleError"] = "Title is required"
	}
	if content == "" {
		formErrors["contentError"] = "Content is required"
	}

	// If there are validation errors, show them inline
	if len(formErrors) > 0 {
		formData := map[string]interface{}{
			"Title":   title,
			"Content": content,
			"Author":  author,
		}

		// Add errors to form data
		for k, v := range formErrors {
			formData[k] = v
		}

		h.renderFormError(w, r, "create-post.html", "Please fix the errors below", formData)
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
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Method not allowed", http.StatusMethodNotAllowed)
		} else {
			h.renderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	ctx := r.Context()

	// Parse form data
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Failed to parse form", http.StatusBadRequest)
		} else {
			h.renderError(w, "Failed to parse form", http.StatusBadRequest)
		}
		return
	}

	postID := r.FormValue("post_id")
	content := r.FormValue("content")
	author := r.FormValue("author")

	// Validate inputs
	formErrors := make(map[string]string)
	if postID == "" {
		formErrors["postIDError"] = "Post ID is missing"
	}
	if content == "" {
		formErrors["commentError"] = "Comment content is required"
	}

	if len(formErrors) > 0 {
		// Get the post to display it along with the error
		post, err := h.postService.GetPost(ctx, postID)
		if err == nil {
			comments, _ := h.commentService.GetCommentsByPostID(ctx, postID)
			viewModel := h.convertToPostViewModel(post, comments)

			data := map[string]interface{}{
				"Post":         viewModel,
				"CommentDraft": content,
				"AuthorDraft":  author,
			}

			// Add errors to data
			for k, v := range formErrors {
				data[k] = v
			}

			h.renderPartialError(w, "post.html", data, "comment", "Please fix the errors below")
		} else {
			h.renderError(w, "Post not found", http.StatusNotFound)
		}
		return
	}

	if author == "" {
		author = "Anonymous"
	}

	// Check if post exists and is not archived
	post, err := h.postService.GetPost(ctx, postID)
	if err != nil {
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Post not found", http.StatusNotFound)
		} else {
			h.renderError(w, "Post not found", http.StatusNotFound)
		}
		return
	}

	if !post.ArchivedAt.IsZero() {
		comments, _ := h.commentService.GetCommentsByPostID(ctx, postID)
		viewModel := h.convertToPostViewModel(post, comments)

		data := map[string]interface{}{
			"Post":         viewModel,
			"CommentDraft": content,
			"AuthorDraft":  author,
			"commentError": "Cannot comment on archived posts",
		}

		h.renderPartialError(w, "post.html", data, "comment", "Cannot comment on archived posts")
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
// Use this only for catastrophic errors where continuing is impossible
func (h *PostHandler) renderError(w http.ResponseWriter, message string, status int) {
	w.WriteHeader(status)
	err := h.templates.ExecuteTemplate(w, "error.html", map[string]interface{}{
		"Code":    status,
		"Message": message,
	})
	if err != nil {
		// If template rendering fails during error handling, fall back to simple text
		http.Error(w, message, status)
	}
}

// renderFormError displays an inline error on the form page without redirecting
func (h *PostHandler) renderFormError(w http.ResponseWriter, r *http.Request, templateName string, message string, formData map[string]interface{}) {
	// Preserve status 200 to keep the user on the same page
	data := map[string]interface{}{
		"Error": message,
	}

	// Add form data if provided
	if formData != nil {
		for k, v := range formData {
			data[k] = v
		}
	}

	err := h.templates.ExecuteTemplate(w, templateName, data)
	if err != nil {
		// Fall back to standard error if template fails
		h.renderError(w, err.Error(), http.StatusInternalServerError)
	}
}

// renderPartialError shows the page but displays an error message for a specific component
func (h *PostHandler) renderPartialError(w http.ResponseWriter, templateName string, data map[string]interface{}, componentName string, errorMessage string) {
	// Add the component-specific error
	data[componentName+"Error"] = errorMessage

	err := h.templates.ExecuteTemplate(w, templateName, data)
	if err != nil {
		// Fall back to standard error if template fails
		h.renderError(w, err.Error(), http.StatusInternalServerError)
	}
}

// handleJSONError returns a JSON error response for AJAX requests
func (h *PostHandler) handleJSONError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(map[string]string{"error": message})
	if err != nil {
		http.Error(w, message, status)
	}
}

// renderTemplateWithError renders a template with an error message in the data context
func (h *PostHandler) renderTemplateWithError(w http.ResponseWriter, templateName string, data map[string]interface{}, status int) {
	w.WriteHeader(status)
	err := h.templates.ExecuteTemplate(w, templateName, data)
	if err != nil {
		// If template rendering fails, fall back to simple error
		h.renderError(w, "Failed to render page", http.StatusInternalServerError)
	}
}

// HandleArchivePost handles requests to archive a post
func (h *PostHandler) HandleArchivePost(w http.ResponseWriter, r *http.Request) {
	// Only allow POST method for archiving
	if r.Method != http.MethodPost {
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Method not allowed", http.StatusMethodNotAllowed)
		} else {
			h.renderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	// Extract post ID from URL path
	id := strings.TrimPrefix(r.URL.Path, "/archive/")
	if id == "" {
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Post ID is required", http.StatusBadRequest)
		} else {
			h.renderError(w, "Post ID is required", http.StatusBadRequest)
		}
		return
	}

	ctx := r.Context()

	// Archive the post
	if err := h.postService.ArchivePost(ctx, id); err != nil {
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Failed to archive post: "+err.Error(), http.StatusInternalServerError)
		} else {
			h.renderError(w, "Failed to archive post: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Respond based on request type
	if isAJAXRequest(r) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"success": "Post archived successfully"})
	} else {
		// Redirect to archive page
		http.Redirect(w, r, "/archive", http.StatusSeeOther)
	}
}

// HandleDeletePost handles requests to delete a post
func (h *PostHandler) HandleDeletePost(w http.ResponseWriter, r *http.Request) {
	// Only allow POST method for deletion
	if r.Method != http.MethodPost {
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Method not allowed", http.StatusMethodNotAllowed)
		} else {
			h.renderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	// Extract post ID from URL path
	id := strings.TrimPrefix(r.URL.Path, "/delete/")
	if id == "" {
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Post ID is required", http.StatusBadRequest)
		} else {
			h.renderError(w, "Post ID is required", http.StatusBadRequest)
		}
		return
	}

	ctx := r.Context()

	// Delete the post
	if err := h.postService.DeletePost(ctx, id); err != nil {
		if isAJAXRequest(r) {
			h.handleJSONError(w, "Failed to delete post: "+err.Error(), http.StatusInternalServerError)
		} else {
			h.renderError(w, "Failed to delete post: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Respond based on request type
	if isAJAXRequest(r) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"success": "Post deleted successfully"})
	} else {
		// Redirect to home page
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// isAJAXRequest checks if the request is an AJAX request
func isAJAXRequest(r *http.Request) bool {
	return r.Header.Get("X-Requested-With") == "XMLHttpRequest"
}

// GetProfilePage handles GET requests to the user profile page
func (h *PostHandler) GetProfilePage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract user data from the session context using the context keys
	userID, ok := ctx.Value(appctx.UserIDKey).(string)
	if !ok || userID == "" {
		// Instead of error page, redirect to login with return URL
		returnURL := r.URL.String()
		http.Redirect(w, r, "/?login=required&return="+returnURL, http.StatusSeeOther)
		return
	}

	// Get user profile data from context
	userName, _ := ctx.Value(appctx.UserNameKey).(string)
	avatarURL, _ := ctx.Value(appctx.UserAvatarKey).(string)

	// Initialize data with basic user information
	data := map[string]interface{}{
		"UserID":     userID,
		"UserName":   userName,
		"AvatarURL":  avatarURL,
		"SessionID":  ctx.Value(appctx.SessionIDKey),
		"JoinedDate": time.Now().Add(-time.Duration(30*24) * time.Hour).Format("Jan 02, 2006"), // Default joined date
	}

	// Get user's posts using the efficient method
	userPosts, err := h.postService.GetPostsByUserID(ctx, userID)
	if err != nil {
		// Show partial data with error message instead of full error page
		data["PostsError"] = "Unable to load your posts at this time"
		data["PostsCount"] = 0
		data["RecentPosts"] = []*models.Post{}
	} else {
		data["PostsCount"] = len(userPosts)
		data["RecentPosts"] = limitPosts(userPosts, 5)
	}

	// Get user's comments using the efficient method
	userComments, err := h.commentService.GetCommentsByUserID(ctx, userID)
	if err != nil {
		// Show partial data with error message
		data["CommentsError"] = "Unable to load your comments at this time"
		data["CommentsCount"] = 0
		data["RecentComments"] = []*models.Comment{}
	} else {
		data["CommentsCount"] = len(userComments)
		data["RecentComments"] = limitComments(userComments, 5)
	}

	// Calculate image count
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

	// Add additional data
	data["TotalImages"] = imagesCount

	// Set joined date based on post count if not already set
	if _, exists := data["JoinedDate"]; !exists {
		postsCount, _ := data["PostsCount"].(int)
		data["JoinedDate"] = time.Now().Add(-time.Duration(24*postsCount) * time.Hour).Format("Jan 02, 2006") // Mock joined date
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
