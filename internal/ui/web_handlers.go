package ui

import (
	"encoding/json"
	"html/template"
	"io"
	"log/slog"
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
		slog.Error("Failed to fetch posts for catalog", "error", err)
		h.renderError(w, http.StatusInternalServerError, "Failed to fetch posts")
		return
	}
	w.Header().Set("Content-Type", "text/html")
	if err := h.templates["catalog"].Execute(w, posts); err != nil {
		slog.Error("Failed to execute catalog template", "error", err)
	}
}

func (h *WebHandler) HandleArchive(w http.ResponseWriter, r *http.Request) {
	posts, err := h.postService.GetAllPostsIncludingDeleted(r.Context())
	if err != nil {
		slog.Error("Failed to fetch posts for archive", "error", err)
		h.renderError(w, http.StatusInternalServerError, "Failed to fetch posts")
		return
	}
	w.Header().Set("Content-Type", "text/html")
	if err := h.templates["archive"].Execute(w, posts); err != nil {
		slog.Error("Failed to execute archive template", "error", err)
	}
}

func (h *WebHandler) HandleCreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "text/html")
		if err := h.templates["createPost"].Execute(w, nil); err != nil {
			slog.Error("Failed to execute createPost template", "error", err)
		}
	} else if r.Method == http.MethodPost {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			slog.Error("Failed to parse multipart form", "error", err)
			h.renderError(w, http.StatusBadRequest, "Invalid form data")
			return
		}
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
				if err := h.sessionService.UpdateSession(r.Context(), sess); err != nil {
					slog.Error("Failed to update session", "error", err)
				}
			}
		}
		file, header, err := r.FormFile("image")
		if err == nil && file != nil {
			defer file.Close()
			content, err := io.ReadAll(file)
			if err != nil {
				slog.Error("Failed to read image file", "error", err)
				h.renderError(w, http.StatusInternalServerError, "Failed to read image")
				return
			}
			imageURL, err := h.s3Adapter.UploadObject("posts", header.Filename, content)
			if err != nil {
				slog.Error("Failed to upload image to S3", "error", err, "filename", header.Filename)
				h.renderError(w, http.StatusInternalServerError, "Failed to upload image")
				return
			}
			post.ImageLink = imageURL
		}
		err = h.postService.CreatePost(r.Context(), post)
		if err != nil {
			slog.Error("Failed to create post", "error", err)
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
		slog.Error("Invalid post ID", "error", err, "id", idStr)
		h.renderError(w, http.StatusBadRequest, "Invalid post ID")
		return
	}
	post, err := h.postService.GetPostByID(r.Context(), id)
	if err != nil {
		slog.Error("Failed to get post by ID", "error", err, "id", id)
		h.renderError(w, http.StatusNotFound, "Post not found")
		return
	}
	comments, err := h.commentService.GetCommentsByPostID(r.Context(), id)
	if err != nil {
		slog.Error("Failed to fetch comments", "error", err, "post_id", id)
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
		if err := h.templates["archivePost"].Execute(w, data); err != nil {
			slog.Error("Failed to execute archivePost template", "error", err)
		}
		return
	}
	if err := h.templates["post"].Execute(w, data); err != nil {
		slog.Error("Failed to execute post template", "error", err)
	}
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
		slog.Error("Failed to get random character", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to get character"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"name": char.Name, "image": char.Image})
}

func (h *WebHandler) HandleError(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	if err := h.templates["error"].Execute(w, map[string]any{"Code": 500, "Message": "Sample error"}); err != nil {
		slog.Error("Failed to execute error template", "error", err)
	}
}

func (h *WebHandler) renderError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	if err := h.templates["error"].Execute(w, map[string]any{"Code": status, "Message": msg}); err != nil {
		slog.Error("Failed to execute error template", "error", err, "status", status, "message", msg)
	}
}
