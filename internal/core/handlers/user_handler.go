package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	appctx "1337b04rd/internal/core/context"
	"1337b04rd/internal/port"
)

// UserHandler handles HTTP requests for user operations
type UserHandler struct {
	userService port.UserService
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(userService port.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// UpdateUserName handles the API request to update a user's name
func (h *UserHandler) UpdateUserName(w http.ResponseWriter, r *http.Request) {
	// Only allow POST method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()

	// Get user ID from context
	userID, ok := ctx.Value(appctx.UserIDKey).(string)
	if !ok || userID == "" {
		slog.Error("User ID not found in context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse JSON request body
	var request struct {
		Name string `json:"name"`
	}

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		slog.Error("Failed to decode request body", slog.String("error", err.Error()))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate name
	if request.Name == "" {
		http.Error(w, "Name cannot be empty", http.StatusBadRequest)
		return
	}

	// Update user name
	err = h.userService.UpdateUserName(ctx, userID, request.Name)
	if err != nil {
		slog.Error("Failed to update user name", slog.String("userID", userID),
			slog.String("name", request.Name), slog.String("error", err.Error()))
		http.Error(w, "Failed to update name", http.StatusInternalServerError)
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "success",
		"name":   request.Name,
	})
}
