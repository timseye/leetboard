package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/services"
	"1337b04rd/internal/ui/middleware"
)

type CommentHandler struct {
	commentService *services.CommentService
}

func NewCommentHandler(service *services.CommentService) *CommentHandler {
	return &CommentHandler{commentService: service}
}

func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	var incoming struct {
		PostID   int    `json:"post_id"`
		ParentID *int   `json:"parent_id"`
		Content  string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	sess, _ := middleware.GetSessionFromContext(r.Context())
	comment := entities.Comment{
		PostID:   incoming.PostID,
		ParentID: incoming.ParentID,
		Content:  incoming.Content,
	}
	// Trust server-side session for identity (includes user-provided override persisted during post creation)
	if sess != nil {
		comment.UserName = sess.UserName
		comment.AvatarURL = sess.AvatarURL
	}
	if err := h.commentService.CreateComment(r.Context(), &comment); err != nil {
		http.Error(w, "Failed to create comment", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(comment)
}

func (h *CommentHandler) GetCommentsByPostID(w http.ResponseWriter, r *http.Request) {
	postIDStr := r.URL.Query().Get("post_id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}
	comments, err := h.commentService.GetCommentsByPostID(r.Context(), postID)
	if err != nil {
		http.Error(w, "Failed to fetch comments", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comments)
}
