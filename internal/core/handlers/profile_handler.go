package handlers

import (
	appctx "1337b04rd/internal/core/context"
	"log/slog"
	"net/http"
)

func (h *PostHandler) GetProfilePage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get session data from context using proper context keys
	userID, ok := ctx.Value(appctx.UserIDKey).(string)
	userName, userNameOk := ctx.Value(appctx.UserNameKey).(string)
	userAvatar, userAvatarOk := ctx.Value(appctx.UserAvatarKey).(string)
	sessionID, sessionIDOk := ctx.Value(appctx.SessionIDKey).(string)
	
	if !ok || !userNameOk || !userAvatarOk || !sessionIDOk || userID == "" {
		slog.Error("Session data not found in context")
		h.writeTemplate(w, "profile.html", ProfileData{
			Error: "Session not found",
		})
		return
	}

	posts, err := h.postService.GetPostsByUserID(ctx, userID)
	if err != nil {
		slog.Error("Failed to get user posts", slog.String("userID", userID), slog.String("error", err.Error()))
	}

	comments, err := h.commentService.GetCommentsByUserID(ctx, userID)
	if err != nil {
		slog.Error("Failed to get user comments", slog.String("userID", userID), slog.String("error", err.Error()))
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
		UserName:      userName,
		AvatarURL:     userAvatar,
		SessionID:     sessionID,
		PostsCount:    len(posts),
		CommentsCount: len(comments),
		TotalImages:   totalImages,
	}

	h.writeTemplate(w, "profile.html", profileData)
}
