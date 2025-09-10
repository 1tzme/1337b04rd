package handlers

import (
	"1337b04rd/internal/port"
	"html/template"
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

	posts, err := h.postService.GetAllPosts(ctx)
	if err != nil {
		h.writeTemplate(w, "catalog.html", CatalogData{Error: "Failed to load posts"})
		return
	}

	catalogData := CatalogData{Posts: make([]*PostCardData, 0, len(posts))}
	for _, post := range posts {
		comments, err := h.commentService.GetCommentsByPostID(ctx, post.ID)
		commentsCount := 0
		if err == nil {
			commentsCount = len(comments)
		}

		catalogData.Posts = append(catalogData.Posts, &PostCardData{
			ID:            post.ID,
			Title:         post.Title,
			ImageLink:     post.ImagePath,
			CommentsCount: commentsCount,
		})
	}

	h.writeTemplate(w, "catalog.html", catalogData)
}

func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	postID := strings.TrimPrefix(r.URL.Path, "/post/")
	if postID == "" {
		h.writeError(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := h.postService.GetPost(ctx, postID)
	if err != nil {
		h.writeError(w, "Post not found", http.StatusNotFound)
		return
	}

	comments, err := h.commentService.GetCommentsByPostID(ctx, postID)
	commentError := ""
	if err != nil {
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

	h.writeTemplate(w, "post.html", postData)
}
