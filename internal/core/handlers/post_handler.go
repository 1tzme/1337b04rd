package handlers

import (
	"1337b04rd/internal/port"
	"html/template"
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
