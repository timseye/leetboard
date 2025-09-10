package ui

import (
	"context"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"1337b04rd/internal/domain/services"
	"1337b04rd/internal/infrastructure/adapters"
	"1337b04rd/internal/ui/handlers"
	"1337b04rd/internal/ui/middleware"
)

type Server struct {
	mux               *http.ServeMux
	postService       *services.PostService
	commentService    *services.CommentService
	sessionService    *services.SessionService
	s3Adapter         *adapters.S3Adapter
	templates         map[string]*template.Template
	sessionMiddleware *middleware.SessionMiddleware
	webHandler        *WebHandler
	commentHandler    *handlers.CommentHandler
	sessionHandler    *handlers.SessionHandler
}

func NewServer(
	postService *services.PostService,
	commentService *services.CommentService,
	sessionService *services.SessionService,
	s3Adapter *adapters.S3Adapter,
	sessionMiddleware *middleware.SessionMiddleware,
) *Server {
	s := &Server{
		mux:               http.NewServeMux(),
		postService:       postService,
		commentService:    commentService,
		sessionService:    sessionService,
		s3Adapter:         s3Adapter,
		sessionMiddleware: sessionMiddleware,
	}
	s.setupTemplates()
	s.webHandler = NewWebHandler(postService, commentService, sessionService, s3Adapter, s.templates)
	s.commentHandler = handlers.NewCommentHandler(commentService)
	s.sessionHandler = handlers.NewSessionHandler(sessionService)
	s.setupRoutes()
	return s
}

func (s *Server) setupTemplates() {
	s.templates = make(map[string]*template.Template)
	s.templates["catalog"] = template.Must(template.ParseFiles("templates/catalog.html"))
	s.templates["archive"] = template.Must(template.ParseFiles("templates/archive.html"))
	s.templates["createPost"] = template.Must(template.ParseFiles("templates/create-post.html"))
	s.templates["post"] = template.Must(template.ParseFiles("templates/post.html"))
	s.templates["archivePost"] = template.Must(template.ParseFiles("templates/archive-post.html"))
	s.templates["error"] = template.Must(template.ParseFiles("templates/error.html"))
}

func (s *Server) setupRoutes() {
	// Serve static files
	s.mux.Handle("/storage/", http.StripPrefix("/storage/", http.FileServer(http.Dir("./storage"))))

	// Routes
	s.mux.HandleFunc("/", s.webHandler.HandleCatalog)
	s.mux.HandleFunc("/archive", s.webHandler.HandleArchive)
	s.mux.HandleFunc("/create-post", s.webHandler.HandleCreatePost)
	s.mux.HandleFunc("/post/", s.webHandler.HandlePost)
	s.mux.HandleFunc("/comments", s.handleComments)
	s.mux.HandleFunc("/sessions", s.handleSessions)
	s.mux.HandleFunc("/sessions/", s.handleSessionByID)
	s.mux.HandleFunc("/me", s.webHandler.HandleMe)
	s.mux.HandleFunc("/random-character", s.webHandler.HandleRandomCharacter)
	s.mux.HandleFunc("/error", s.webHandler.HandleError)
}

func (s *Server) handleComments(w http.ResponseWriter, r *http.Request) {
	uploader := func(filename string, data []byte) (string, error) {
		return s.s3Adapter.UploadObject("comments", filename, data)
	}
	r = r.WithContext(context.WithValue(r.Context(), "commentImageUploader", uploader))
	switch r.Method {
	case http.MethodGet:
		s.commentHandler.GetCommentsByPostID(w, r)
	case http.MethodPost:
		s.commentHandler.CreateComment(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.sessionHandler.CreateSession(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSessionByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/sessions/")
	if id == "" {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.sessionHandler.GetSessionByID(w, r, id)
	case http.MethodDelete:
		s.sessionHandler.DeleteSession(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) Run(port string) {
	// Start cleanup goroutine
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			s.postService.DeleteExpiredPosts(context.Background())
		}
	}()

	server := &http.Server{
		Addr:    ":" + port,
		Handler: s.sessionMiddleware.SessionHandler(s.mux),
	}

	go func() {
		slog.Info("Starting server", "port", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("Server exited")
}
