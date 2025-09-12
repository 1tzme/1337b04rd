package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
)

func (h *PostHandler) writeTemplate(w http.ResponseWriter, templateName string, data interface{}) {
	w.Header().Set("Content-Type", "text/html")

	if err := h.templates.ExecuteTemplate(w, templateName, data); err != nil {
		slog.Error("Failed to render template", slog.String("template", templateName), slog.String("error", err.Error()))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (h *PostHandler) writeError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(statusCode)

	errorData := map[string]interface{}{
		"Code":    strconv.Itoa(statusCode),
		"Message": message,
	}

	if err := h.templates.ExecuteTemplate(w, "error.html", errorData); err != nil {
		slog.Error("Failed to render error template", slog.String("error", err.Error()))
		http.Error(w, message, statusCode)
	}
}
