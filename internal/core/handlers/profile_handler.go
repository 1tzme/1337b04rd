package handlers

import (
	"1337b04rd/internal/core/models"
	"log/slog"
	"net/http"
)

func (h *PostHandler) GetProfilePage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	session, ok := ctx.Value("session").(*models.Session)
	if !ok {
		h.writeTemplate(w, "profile.html", ProfileData{
			Error: "Session not found",
		})
		return
	}

	posts, err := h.postService.GetPostsByUserID(ctx, session.UserID)
	if err != nil {
		slog.Error("Failed to get user posts", slog.String("userID", session.UserID), slog.String("error", err.Error()))
	}

	comments, err := h.commentService.GetCommentsByUserID(ctx, session.UserID)
	if err != nil {
		slog.Error("Failed to get user comments", slog.String("userID", session.UserID), slog.String("error", err.Error()))
	}

	totalImages := 0
	for _, post := range posts {
		if post.ImagePath != "" {
			totalImages++
		}
	}
	for _, comment := range comments {
		if comment.ImagePath != "" {
			totalImages++
		}
	}

	profileData := ProfileData{
		UserName:      session.UserName,
		AvatarURL:     session.Avatar,
		SessionID:     session.ID,
		PostsCount:    len(posts),
		CommentsCount: len(comments),
		TotalImages:   totalImages,
	}

	h.writeTemplate(w, "profile.html", profileData)
}
