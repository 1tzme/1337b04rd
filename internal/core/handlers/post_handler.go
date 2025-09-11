package handlers

import (
	"1337b04rd/internal/core/models"
	"1337b04rd/internal/port"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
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

	posts, err := h.postService.GetAllPosts(ctx)
	if err != nil {
		slog.Error("Failed to get active posts", slog.String("error", err.Error()))
		h.writeTemplate(w, "catalog.html", CatalogData{Error: "Failed to load posts"})
		return
	}

	catalogData := CatalogData{Posts: make([]*PostCardData, 0, len(posts))}
	for _, post := range posts {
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
		DataTime:      post.CreatedAt.Format("Jan 02, 2006 at 15:04"),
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
			DataTime:   comment.CreatedAt.Format("Jan 02, 2006 at 15:04"),
			ReplyToID:  comment.ReplyToID,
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

	session, ok := ctx.Value("session").(*models.Session)
	if !ok {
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
	if err != nil {
		h.writeError(w, "Failed to process image", http.StatusBadRequest)
		return
	}

	post, err := h.postService.CreatePost(ctx, title, text, file, session.UserID, session.UserName, session.Avatar)
	if err != nil {
		h.writeError(w, "Failed to create post", http.StatusInternalServerError)
		return
	}
	if file != nil {
		file.Close()
	}

	http.Redirect(w, r, "/post"+post.ID, http.StatusSeeOther)
}

func (h *PostHandler) GetCreatePostPage(w http.ResponseWriter, r *http.Request) {
	h.writeTemplate(w, "create-post.html", CreatePostData{})
}
