package handlers

import (
	"net/http"
	"strconv"
)

func (h *PostHandler) writeTemplate(w http.ResponseWriter, templateName string, data interface{}) {
	w.Header().Set("Content-Type", "text/html")

	err := h.templates.ExecuteTemplate(w, templateName, data)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (h *PostHandler) writeError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content_Type", "text/html")
	w.WriteHeader(statusCode)

	errorData := map[string]interface{}{
		"Code":    strconv.Itoa(statusCode),
		"Message": message,
	}

	err := h.templates.ExecuteTemplate(w, "error.html", errorData)
	if err != nil {
		http.Error(w, message, statusCode)
	}
}
