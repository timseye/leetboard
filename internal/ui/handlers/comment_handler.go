package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/services"
	"1337b04rd/internal/ui/middleware"
	"strings"
)

type CommentHandler struct {
	commentService *services.CommentService
}

func NewCommentHandler(service *services.CommentService) *CommentHandler {
	return &CommentHandler{commentService: service}
}

func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	// Support JSON and multipart (for optional image)
	var incoming struct {
		PostID   int    `json:"post_id"`
		ParentID *int   `json:"parent_id"`
		Content  string `json:"content"`
		ImageURL string `json:"image_url"`
	}
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}
		// read fields
		incoming.Content = r.FormValue("content")
		if v := r.FormValue("post_id"); v != "" {
			if id, err := strconv.Atoi(v); err == nil {
				incoming.PostID = id
			}
		}
		if v := r.FormValue("parent_id"); v != "" {
			if id, err := strconv.Atoi(v); err == nil {
				incoming.ParentID = &id
			}
		}
		// image file optional
		file, header, err := r.FormFile("image")
		if err == nil && file != nil {
			defer file.Close()
			content, _ := io.ReadAll(file)
			// Store via local URL endpoint exposed by main under /storage; use a minimal uploader via a callback on the request context
			if uploader, ok := r.Context().Value("commentImageUploader").(func(filename string, data []byte) (string, error)); ok {
				if url, err := uploader(header.Filename, content); err == nil {
					incoming.ImageURL = url
				}
			}
		}
	} else {
		if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
	}
	sess, _ := middleware.GetSessionFromContext(r.Context())
	comment := entities.Comment{
		PostID:   incoming.PostID,
		ParentID: incoming.ParentID,
		Content:  incoming.Content,
	}
	if incoming.ImageURL != "" {
		comment.ImageLink = incoming.ImageURL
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
