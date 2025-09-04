package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/ports"
)

type CommentHandler struct {
	commentRepo ports.CommentRepository
}

func NewCommentHandler(repo ports.CommentRepository) *CommentHandler {
	return &CommentHandler{commentRepo: repo}
}

func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	var comment entities.Comment
	if err := json.NewDecoder(r.Body).Decode(&comment); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if err := h.commentRepo.Create(r.Context(), &comment); err != nil {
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
	comments, err := h.commentRepo.GetByPostID(r.Context(), postID)
	if err != nil {
		http.Error(w, "Failed to fetch comments", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comments)
}
