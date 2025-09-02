// filepath: /home/timseye/1337b04rd/internal/ui/handlers/post_handler.go
package handlers

import (
	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/ports"
	"encoding/json"
	"net/http"
)

type PostHandler struct {
	postRepo ports.PostRepository
}

func NewPostHandler(repo ports.PostRepository) *PostHandler {
	return &PostHandler{postRepo: repo}
}

func (h *PostHandler) GetAllPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := h.postRepo.GetAll(r.Context())
	if err != nil {
		http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	var post entities.Post
	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if err := h.postRepo.Create(r.Context(), &post); err != nil {
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(post)
}
