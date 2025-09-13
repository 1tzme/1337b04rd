package handlers

import (
	"log/slog"
	"net/http"
	"strings"
	"time"
)

func (h *PostHandler) GetArchive(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	posts, err := h.postService.GetAllPosts(ctx)
	if err != nil {
		h.writeTemplate(w, "archive.html", ArchiveData{Error: "Failed to load archived post"})
		return
	}

	archiveData := ArchiveData{Posts: make([]*ArchivedPostData, 0)}
	for _, post := range posts {
		if post.ArchivedAt.IsZero() {
			continue
		}

		comments, err := h.commentService.GetCommentsByPostID(ctx, post.ID)
		if err != nil {
			slog.Warn("Failed to get comments", slog.String("postID", post.ID), slog.String("error", err.Error()))
			continue
		}

		commentData := make([]*CommentData, 0, len(comments))
		for _, comment := range comments {
			commentData = append(commentData, &CommentData{
				CommentID:  comment.ID,
				Content:    comment.Text,
				ImageLink:  comment.ImagePath,
				UserName:   comment.UserName,
				AvatarLink: comment.Avatar,
				DataTime:   comment.CreatedAt.In(time.FixedZone("UTC+5", 5*60*60)).Format("Jan 02, 2006 at 15:04"),
				ReplyToID:  comment.ReplyToID,
			})
		}

		archiveData.Posts = append(archiveData.Posts, &ArchivedPostData{
			ID:         post.ID,
			Title:      post.Title,
			UserName:   post.UserName,
			CreatedAt:  post.CreatedAt,
			ArchivedAt: post.ArchivedAt,
			Comments:   commentData,
		})
	}

	h.writeTemplate(w, "archive.html", archiveData)
}

func (h *PostHandler) GetArchivedPost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	postID := strings.TrimPrefix(r.URL.Path, "/archived-post/")

	if postID == "" {
		h.writeError(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := h.postService.GetPost(ctx, postID)
	if err != nil {
		slog.Error("Failed to get archived post", slog.String("postID", postID), slog.String("error", err.Error()))
		h.writeError(w, "Archived post not found", http.StatusNotFound)
		return
	}

	if post.ArchivedAt.IsZero() {
		h.writeError(w, "Post is not archived", http.StatusNotFound)
		return
	}

	comments, err := h.commentService.GetCommentsByPostID(ctx, postID)
	commentError := ""
	if err != nil {
		slog.Error("Failed to get comments for archived post", slog.String("postID", postID), slog.String("error", err.Error()))
		commentError = "Failed to load comments"
	}

	archivedPostData := &ArchivedPostPageData{
		Post: &ArchivedPostDetail{
			ID:         post.ID,
			Title:      post.Title,
			Content:    post.Text,
			ImageURL:   post.ImagePath,
			CreatedAt:  post.CreatedAt,
			ArchivedAt: post.ArchivedAt,
			UserName:   post.UserName,
			UserAvatar: post.Avatar,
		},
		Comments:     make([]*CommentData, 0, len(comments)),
		CommentError: commentError,
	}

	for _, comment := range comments {
		archivedPostData.Comments = append(archivedPostData.Comments, &CommentData{
			CommentID:  comment.ID,
			Content:    comment.Text,
			ImageLink:  comment.ImagePath,
			UserName:   comment.UserName,
			AvatarLink: comment.Avatar,
			DataTime:   comment.CreatedAt.In(time.FixedZone("UTC+5", 5*60*60)).Format("Jan 02, 2006 at 15:04"),
			ReplyToID:  comment.ReplyToID,
		})
	}

	h.writeTemplate(w, "archive-post.html", archivedPostData)
}

func (h *PostHandler) HandleArchivePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()
	postID := strings.TrimPrefix(r.URL.Path, "/archive/")

	if postID == "" {
		h.writeError(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	err := h.postService.ArchivePost(ctx, postID)
	if err != nil {
		slog.Error("Failed to archive post", slog.String("postID", postID), slog.String("error", err.Error()))
		h.writeError(w, "Failed to archive post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
