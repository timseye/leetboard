package ui

import (
	"encoding/json"
	"html/template"
	"io"
	"net/http"
	"strconv"
	"strings"

	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/services"
	"1337b04rd/internal/infrastructure/adapters"
	"1337b04rd/internal/ui/middleware"
)

type WebHandler struct {
	postService    *services.PostService
	commentService *services.CommentService
	sessionService *services.SessionService
	s3Adapter      *adapters.S3Adapter
	templates      map[string]*template.Template
}

func NewWebHandler(
	postService *services.PostService,
	commentService *services.CommentService,
	sessionService *services.SessionService,
	s3Adapter *adapters.S3Adapter,
	templates map[string]*template.Template,
) *WebHandler {
	return &WebHandler{
		postService:    postService,
		commentService: commentService,
		sessionService: sessionService,
		s3Adapter:      s3Adapter,
		templates:      templates,
	}
}

func (h *WebHandler) HandleCatalog(w http.ResponseWriter, r *http.Request) {
	posts, err := h.postService.GetAllPosts(r.Context())
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, "Failed to fetch posts")
		return
	}
	w.Header().Set("Content-Type", "text/html")
	h.templates["catalog"].Execute(w, posts)
}

func (h *WebHandler) HandleArchive(w http.ResponseWriter, r *http.Request) {
	posts, err := h.postService.GetAllPostsIncludingDeleted(r.Context())
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, "Failed to fetch posts")
		return
	}
	w.Header().Set("Content-Type", "text/html")
	h.templates["archive"].Execute(w, posts)
}

func (h *WebHandler) HandleCreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "text/html")
		h.templates["createPost"].Execute(w, nil)
	} else if r.Method == http.MethodPost {
		r.ParseMultipartForm(32 << 20)
		post := &entities.Post{
			Title:   r.FormValue("title"),
			Content: r.FormValue("content"),
		}
		if sess, ok := middleware.GetSessionFromContext(r.Context()); ok && sess != nil {
			name := r.FormValue("name")
			if name == "" {
				name = sess.UserName
			}
			post.UserName = name
			post.AvatarURL = sess.AvatarURL
			if name != sess.UserName {
				sess.UserName = name
				_ = h.sessionService.UpdateSession(r.Context(), sess)
			}
		}
		file, header, err := r.FormFile("image")
		if err == nil && file != nil {
			defer file.Close()
			content, err := io.ReadAll(file)
			if err != nil {
				h.renderError(w, http.StatusInternalServerError, "Failed to read image")
				return
			}
			imageURL, err := h.s3Adapter.UploadObject("posts", header.Filename, content)
			if err != nil {
				h.renderError(w, http.StatusInternalServerError, "Failed to upload image")
				return
			}
			post.ImageLink = imageURL
		}
		err = h.postService.CreatePost(r.Context(), post)
		if err != nil {
			h.renderError(w, http.StatusInternalServerError, "Failed to create post")
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (h *WebHandler) HandlePost(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/post/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.renderError(w, http.StatusBadRequest, "Invalid post ID")
		return
	}
	post, err := h.postService.GetPostByID(r.Context(), id)
	if err != nil {
		h.renderError(w, http.StatusNotFound, "Post not found")
		return
	}
	comments, err := h.commentService.GetCommentsByPostID(r.Context(), id)
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, "Failed to fetch comments")
		return
	}
	data := struct {
		Post     *entities.Post
		Comments []*entities.Comment
	}{
		Post:     post,
		Comments: comments,
	}
	w.Header().Set("Content-Type", "text/html")
	if post.DeletedAt != nil {
		h.templates["archivePost"].Execute(w, data)
		return
	}
	h.templates["post"].Execute(w, data)
}

func (h *WebHandler) HandleMe(w http.ResponseWriter, r *http.Request) {
	if sess, ok := middleware.GetSessionFromContext(r.Context()); ok && sess != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"user_name": sess.UserName, "avatar_url": sess.AvatarURL})
		return
	}
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "session not found"})
}

func (h *WebHandler) HandleRandomCharacter(w http.ResponseWriter, r *http.Request) {
	char, err := h.sessionService.AvatarRandomPreview(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to get character"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"name": char.Name, "image": char.Image})
}

func (h *WebHandler) HandleError(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	h.templates["error"].Execute(w, map[string]any{"Code": 500, "Message": "Sample error"})
}

func (h *WebHandler) renderError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	_ = h.templates["error"].Execute(w, map[string]any{"Code": status, "Message": msg})
}
