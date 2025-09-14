package handlers

import (
	"fmt"
	"html/template"
	"log/slog"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	appctx "1337b04rd/internal/core/context"
	"1337b04rd/internal/port"
)

type PostHandler struct {
	postService    port.PostService
	commentService port.CommentService
	templates      *template.Template
}

func NewPostHandler(postService port.PostService, commentService port.CommentService, templates *template.Template) *PostHandler {
	return &PostHandler{
		postService:    postService,
		commentService: commentService,
		templates:      templates,
	}
}

func (h *PostHandler) GetCatalog(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	slog.Info("Handling GetCatalog request", slog.String("method", r.Method), slog.String("url", r.URL.Path))

	posts, err := h.postService.GetActivePosts(ctx)
	if err != nil {
		slog.Error("Failed to get active posts", slog.String("error", err.Error()))
		h.writeTemplate(w, "catalog.html", CatalogData{Error: "Failed to load posts"})
		return
	}

	catalogData := CatalogData{Posts: make([]*PostCardData, 0, len(posts))}
	for _, post := range posts {
		// Skip archived posts in the catalog view
		if !post.ArchivedAt.IsZero() {
			slog.Warn("Skipping archived post in catalog", slog.String("postID", post.ID))
			continue
		}

		comments, err := h.commentService.GetCommentsByPostID(ctx, post.ID)
		if err != nil {
			slog.Warn("Failed to get comments for post", slog.String("postID", post.ID), slog.String("error", err.Error()))
		}
		commentsCount := len(comments)

		catalogData.Posts = append(catalogData.Posts, &PostCardData{
			ID:            post.ID,
			Title:         post.Title,
			ImageLink:     post.ImagePath,
			CommentsCount: commentsCount,
		})
	}

	slog.Info("Catalog loaded successfully", slog.Int("posts_count", len(catalogData.Posts)))
	h.writeTemplate(w, "catalog.html", catalogData)
}

func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if strings.HasSuffix(r.URL.Path, "/comment") {
		if r.Method == http.MethodPost {
			h.CreateComment(w, r)
			return
		}
		h.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := strings.TrimPrefix(r.URL.Path, "/post/")
	slog.Info("Handling GetPost request", slog.String("postID", postID), slog.String("method", r.Method))
	if postID == "" {
		h.writeError(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := h.postService.GetPost(ctx, postID)
	if err != nil {
		slog.Error("Failed to get post", slog.String("postID", postID), slog.String("error", err.Error()))
		h.writeError(w, "Post not found", http.StatusNotFound)
		return
	}

	// Check if post is archived and redirect to archived view if it is
	if !post.ArchivedAt.IsZero() {
		slog.Info("Post is archived, redirecting to archived view", slog.String("postID", postID))
		http.Redirect(w, r, "/archived-post/"+postID, http.StatusSeeOther)
		return
	}

	comments, err := h.commentService.GetCommentsByPostID(ctx, postID)
	commentError := ""
	if err != nil {
		slog.Error("Failed to get comments", slog.String("postID", postID), slog.String("error", err.Error()))
		commentError = "Failed to laod comments"
	}

	postData := &PostData{
		PostID:        post.ID,
		Title:         post.Title,
		Content:       post.Text,
		ImageLink:     post.ImagePath,
		UserName:      post.UserName,
		UserAvatar:    post.Avatar,
		DataTime:      post.CreatedAt.In(time.FixedZone("UTC+5", 5*60*60)).Format("Jan 02, 2006 at 15:04"),
		Comments:      make([]*CommentData, 0, len(comments)),
		CommentsError: commentError,
	}

	for _, comment := range comments {
		postData.Comments = append(postData.Comments, &CommentData{
			CommentID:  comment.ID,
			Content:    comment.Text,
			ImageLink:  comment.ImagePath,
			UserName:   comment.UserName,
			AvatarLink: comment.Avatar,
			DataTime:   comment.CreatedAt.In(time.FixedZone("UTC+5", 5*60*60)).Format("Jan 02, 2006 at 15:04"),
			ReplyToID:  comment.ReplyToID,
			ReplyDepth: comment.ReplyDepth,
		})
	}

	slog.Info("Post loaded successfully", slog.String("postID", postID), slog.Int("commentsCount", len(postData.Comments)))
	h.writeTemplate(w, "post.html", postData)
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()

	// Get session data from context using proper context keys
	appCtx := r.Context()
	userID, ok := appCtx.Value(appctx.UserIDKey).(string)
	userName, userNameOk := appCtx.Value(appctx.UserNameKey).(string)
	userAvatar, userAvatarOk := appCtx.Value(appctx.UserAvatarKey).(string)

	if !ok || !userNameOk || !userAvatarOk || userID == "" {
		slog.Error("Session data not found in context")
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	title := strings.TrimSpace(r.FormValue("subject"))
	text := strings.TrimSpace(r.FormValue("comment"))
	if title == "" {
		h.writeError(w, "Title is required", http.StatusBadRequest)
		return
	}
	if text == "" {
		h.writeError(w, "Content is required", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil && err != http.ErrMissingFile {
		h.writeError(w, "Failed to process image", http.StatusBadRequest)
		return
	}

	post, err := h.postService.CreatePost(ctx, title, text, file, userID, userName, userAvatar)
	if err != nil {
		h.writeError(w, "Failed to create post", http.StatusInternalServerError)
		return
	}
	if file != nil {
		file.Close()
	}

	http.Redirect(w, r, "/post/"+post.ID, http.StatusSeeOther)
}

func (h *PostHandler) GetCreatePostPage(w http.ResponseWriter, r *http.Request) {
	h.writeTemplate(w, "create-post.html", CreatePostData{})
}

func (h *PostHandler) HandleDeletePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()
	postID := strings.TrimPrefix(r.URL.Path, "/delete/")

	if postID == "" {
		h.writeError(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	err := h.postService.DeletePost(ctx, postID)
	if err != nil {
		slog.Error("Failed to delete post", slog.String("postID", postID), slog.String("error", err.Error()))
		h.writeError(w, "Failed to delete post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *PostHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()

	path := strings.Trim(r.URL.Path, "/")
	path = strings.TrimSuffix(path, "/comment")
	postID := strings.TrimPrefix(path, "post/")

	// Get session data from context using proper context keys
	userID, ok := ctx.Value(appctx.UserIDKey).(string)
	userName, userNameOk := ctx.Value(appctx.UserNameKey).(string)
	userAvatar, userAvatarOk := ctx.Value(appctx.UserAvatarKey).(string)

	if !ok || !userNameOk || !userAvatarOk || userID == "" {
		slog.Error("Session data not found in context", slog.Bool("userID_ok", ok), slog.Bool("userName_ok", userNameOk), slog.Bool("userAvatar_ok", userAvatarOk))
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		slog.Error("Failed to parse multipart form", slog.String("error", err.Error()))
		h.writeError(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	text := strings.TrimSpace(r.FormValue("comment"))
	replyToID := strings.TrimSpace(r.FormValue("reply_to"))

	slog.Info("Creating comment", slog.String("postID", postID), slog.String("text", text), slog.String("replyToID", replyToID), slog.String("userID", userID))
	if text == "" {
		slog.Error("Empty comment text")
		h.writeError(w, "Comment text is required", http.StatusBadRequest)
		return
	}

	var file multipart.File
	if _, fh, err := r.FormFile("file"); err == nil && fh != nil {
		if file, err = fh.Open(); err != nil {
			slog.Error("Failed to open uploaded file", slog.String("error", err.Error()))
			h.writeError(w, "Failed to process image", http.StatusBadRequest)
			return
		}
		defer file.Close()
	} else if err != http.ErrMissingFile {
		slog.Error("Failed to get form file", slog.String("error", err.Error()))
		h.writeError(w, "Failed to process image", http.StatusBadRequest)
		return
	}

	comment, err := h.commentService.CreateComment(ctx, postID, replyToID, text, file, userID, userName, userAvatar)
	if err != nil {
		slog.Error("Failed to create comment", slog.String("error", err.Error()), slog.String("postID", postID), slog.String("userID", userID))
		h.writeError(w, fmt.Sprintf("Failed to create comment: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Info("Comment created successfully", slog.String("commentID", comment.ID), slog.String("postID", postID))
	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}
