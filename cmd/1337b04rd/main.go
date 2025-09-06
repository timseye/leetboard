package main

import (
	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/services"
	"1337b04rd/internal/infrastructure/adapters"
	"1337b04rd/internal/ui/handlers"
	"1337b04rd/internal/ui/middleware"
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	_ "github.com/lib/pq"
)

func main() {
	var port string
	var dbURL string
	flag.StringVar(&port, "port", "8080", "Port to run the server on")
	flag.StringVar(&dbURL, "db", "postgres://user:password@localhost/1337b04rd?sslmode=disable", "Database connection string")
	flag.Parse()

	if len(flag.Args()) > 0 {
		fmt.Fprintf(os.Stderr, "Error: unexpected arguments\n")
		flag.Usage()
		os.Exit(1)
	}

	// Connect to database
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		slog.Error("Failed to ping database", "error", err)
		os.Exit(1)
	}

	// Initialize storage
	storageDir := "./storage"
	if err := os.MkdirAll(storageDir, 0o755); err != nil {
		slog.Error("Failed to create storage directory", "error", err)
		os.Exit(1)
	}
	s3Adapter := adapters.NewS3Adapter(storageDir)

	// Create buckets
	if err := s3Adapter.CreateBucket("posts"); err != nil {
		slog.Error("Failed to create posts bucket", "error", err)
		os.Exit(1)
	}
	if err := s3Adapter.CreateBucket("comments"); err != nil {
		slog.Error("Failed to create comments bucket", "error", err)
		os.Exit(1)
	}
	postAdapter := adapters.NewPostAdapter(db)
	commentAdapter := adapters.NewCommentAdapter(db)
	sessionAdapter := adapters.NewSessionAdapter(db)

	// Create services
	postService := services.NewPostService(postAdapter, commentAdapter)
	commentService := services.NewCommentService(commentAdapter)
	sessionService := services.NewSessionService(sessionAdapter)

	// Create middleware
	sessionMiddleware := middleware.NewSessionMiddleware()

	// Start cleanup goroutine
	go func() {
		ticker := time.NewTicker(5 * time.Minute) // Check every 5 mins
		defer ticker.Stop()
		for range ticker.C {
			postService.DeleteExpiredPosts(context.Background())
		}
	}()

	// Create handlers with injected services
	commentHandler := handlers.NewCommentHandler(commentService)
	sessionHandler := handlers.NewSessionHandler(sessionService)

	mux := http.NewServeMux()
	// Serve static files from storage
	mux.Handle("/storage/", http.StripPrefix("/storage/", http.FileServer(http.Dir(storageDir))))

	// Apply session middleware
	handler := sessionMiddleware.SessionHandler(mux)

	// Register routes
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		posts, err := postService.GetAllPosts(r.Context())
		if err != nil {
			http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
			return
		}
		tmpl, err := template.ParseFiles("templates/catalog.html")
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		tmpl.Execute(w, posts)
	})

	mux.HandleFunc("/archive", func(w http.ResponseWriter, r *http.Request) {
		// Get all posts including deleted
		posts, err := postService.GetAllPostsIncludingDeleted(r.Context())
		if err != nil {
			http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
			return
		}
		tmpl, err := template.ParseFiles("templates/archive.html")
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		tmpl.Execute(w, posts)
	})

	mux.HandleFunc("/create-post", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			tmpl, err := template.ParseFiles("templates/create-post.html")
			if err != nil {
				http.Error(w, "Template error", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html")
			tmpl.Execute(w, nil)
		} else if r.Method == http.MethodPost {
			// Handle form submission
			r.ParseMultipartForm(32 << 20) // 32MB
			post := &entities.Post{
				Title:   r.FormValue("title"),
				Content: r.FormValue("content"),
			}
			file, header, err := r.FormFile("image")
			if err == nil && file != nil {
				defer file.Close()
				content, err := io.ReadAll(file)
				if err != nil {
					http.Error(w, "Failed to read image", http.StatusInternalServerError)
					return
				}
				imageURL, err := s3Adapter.UploadObject("posts", header.Filename, content)
				if err != nil {
					http.Error(w, "Failed to upload image", http.StatusInternalServerError)
					return
				}
				post.ImageLink = imageURL
			}
			err = postService.CreatePost(r.Context(), post)
			if err != nil {
				http.Error(w, "Failed to create post", http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	})
	mux.HandleFunc("/post/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/post/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}
		post, err := postService.GetPostByID(r.Context(), id)
		if err != nil {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		comments, err := commentService.GetCommentsByPostID(r.Context(), id)
		if err != nil {
			http.Error(w, "Failed to fetch comments", http.StatusInternalServerError)
			return
		}
		data := struct {
			Post     *entities.Post
			Comments []*entities.Comment
		}{
			Post:     post,
			Comments: comments,
		}
		tmpl, err := template.ParseFiles("templates/post.html")
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		tmpl.Execute(w, data)
	})
	mux.HandleFunc("/comments", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			commentHandler.GetCommentsByPostID(w, r)
		case http.MethodPost:
			commentHandler.CreateComment(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/sessions", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			sessionHandler.CreateSession(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/sessions/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/sessions/")
		if id == "" {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
		switch r.Method {
		case http.MethodGet:
			sessionHandler.GetSessionByID(w, r, id)
		case http.MethodDelete:
			sessionHandler.DeleteSession(w, r, id)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	server := &http.Server{
		Addr:    ":" + port,
		Handler: handler,
	}

	mux.HandleFunc("/random-character", func(w http.ResponseWriter, r *http.Request) {
		// Create a new RickAndMortyAdapter instance
		adapter := adapters.NewRickAndMortyAdapter()

		// Get a random character
		character, err := adapter.GetRandomCharacter()
		if err != nil {
			http.Error(w, "Unable to fetch character", http.StatusInternalServerError)
			return
		}

		// Set response header to application/json and send the character as JSON
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(character)
	})

	// Graceful shutdown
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
