package main

import (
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

	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/services"
	"1337b04rd/internal/infrastructure/adapters"
	"1337b04rd/internal/ui/handlers"
	"1337b04rd/internal/ui/middleware"

	_ "github.com/lib/pq"
)

func main() {
	var port string
	var dbURL string
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "hacker board\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n  1337b04rd [--port <N>]  \n  1337b04rd --help\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n  --help       Show this screen.\n  --port N     Port number.\n")
	}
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

	// Wait for DB to be ready (retry with backoff up to ~30s)
	{
		deadline := time.Now().Add(30 * time.Second)
		var lastErr error
		for {
			if err := db.Ping(); err == nil {
				break
			} else {
				lastErr = err
			}
			if time.Now().After(deadline) {
				slog.Error("Failed to ping database", "error", lastErr)
				os.Exit(1)
			}
			time.Sleep(1 * time.Second)
		}
	}

	// Apply schema on startup (idempotent) if file present (useful for local runs).
	if _, err := os.Stat("schema.sql"); err == nil {
		if schemaBytes, err := os.ReadFile("schema.sql"); err == nil {
			if _, err := db.Exec(string(schemaBytes)); err != nil {
				slog.Error("Failed to apply schema", "error", err)
				os.Exit(1)
			}
		} else {
			slog.Warn("schema.sql present but unreadable", "error", err)
		}
	} else if !os.IsNotExist(err) {
		slog.Warn("Could not stat schema.sql", "error", err)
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

	// Create middleware (now needs service)
	sessionMiddleware := middleware.NewSessionMiddleware(sessionService)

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

	// Pre-parse templates to avoid parsing on every request
	catalogTmpl := template.Must(template.ParseFiles("templates/catalog.html"))
	archiveTmpl := template.Must(template.ParseFiles("templates/archive.html"))
	createPostTmpl := template.Must(template.ParseFiles("templates/create-post.html"))
	postTmpl := template.Must(template.ParseFiles("templates/post.html"))
	archivePostTmpl := template.Must(template.ParseFiles("templates/archive-post.html"))
	errorTmpl := template.Must(template.ParseFiles("templates/error.html"))

	renderErr := func(w http.ResponseWriter, status int, msg string) {
		w.WriteHeader(status)
		_ = errorTmpl.Execute(w, map[string]any{"Code": status, "Message": msg})
	}
	// Serve static files from storage
	mux.Handle("/storage/", http.StripPrefix("/storage/", http.FileServer(http.Dir(storageDir))))

	// Apply session middleware
	handler := sessionMiddleware.SessionHandler(mux)

	// Register routes
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		posts, err := postService.GetAllPosts(r.Context())
		if err != nil {
			renderErr(w, http.StatusInternalServerError, "Failed to fetch posts")
			return
		}
		w.Header().Set("Content-Type", "text/html")
		catalogTmpl.Execute(w, posts)
	})

	mux.HandleFunc("/archive", func(w http.ResponseWriter, r *http.Request) {
		// Get all posts including deleted
		posts, err := postService.GetAllPostsIncludingDeleted(r.Context())
		if err != nil {
			renderErr(w, http.StatusInternalServerError, "Failed to fetch posts")
			return
		}
		w.Header().Set("Content-Type", "text/html")
		archiveTmpl.Execute(w, posts)
	})

	mux.HandleFunc("/create-post", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "text/html")
			createPostTmpl.Execute(w, nil)
		} else if r.Method == http.MethodPost {
			// Handle form submission
			r.ParseMultipartForm(32 << 20) // 32MB
			post := &entities.Post{
				Title:   r.FormValue("title"),
				Content: r.FormValue("content"),
			}
			// Enrich with session user identity
			if sess, ok := middleware.GetSessionFromContext(r.Context()); ok && sess != nil {
				// Allow user override of name if provided, else session default
				name := r.FormValue("name")
				if name == "" {
					name = sess.UserName
				}
				post.UserName = name
				post.AvatarURL = sess.AvatarURL
				// Persist override back to the session so future comments use it
				if name != sess.UserName {
					sess.UserName = name
					_ = sessionService.UpdateSession(r.Context(), sess)
				}
			}
			file, header, err := r.FormFile("image")
			if err == nil && file != nil {
				defer file.Close()
				content, err := io.ReadAll(file)
				if err != nil {
					renderErr(w, http.StatusInternalServerError, "Failed to read image")
					return
				}
				imageURL, err := s3Adapter.UploadObject("posts", header.Filename, content)
				if err != nil {
					renderErr(w, http.StatusInternalServerError, "Failed to upload image")
					return
				}
				post.ImageLink = imageURL
			}
			err = postService.CreatePost(r.Context(), post)
			if err != nil {
				renderErr(w, http.StatusInternalServerError, "Failed to create post")
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	})
	mux.HandleFunc("/post/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/post/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			renderErr(w, http.StatusBadRequest, "Invalid post ID")
			return
		}
		post, err := postService.GetPostByID(r.Context(), id)
		if err != nil {
			renderErr(w, http.StatusNotFound, "Post not found")
			return
		}
		comments, err := commentService.GetCommentsByPostID(r.Context(), id)
		if err != nil {
			renderErr(w, http.StatusInternalServerError, "Failed to fetch comments")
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
			archivePostTmpl.Execute(w, data)
			return
		}
		postTmpl.Execute(w, data)
	})
	mux.HandleFunc("/comments", func(w http.ResponseWriter, r *http.Request) {
		// inject simple uploader into context for multipart comment uploads
		uploader := func(filename string, data []byte) (string, error) {
			return s3Adapter.UploadObject("comments", filename, data)
		}
		r = r.WithContext(context.WithValue(r.Context(), "commentImageUploader", uploader))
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

	// Optional: simple route to test error page
	mux.HandleFunc("/error", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_ = errorTmpl.Execute(w, map[string]any{"Code": 500, "Message": "Sample error"})
	})

	server := &http.Server{
		Addr:    ":" + port,
		Handler: handler,
	}

	// /me returns current session identity for frontend use
	mux.HandleFunc("/me", func(w http.ResponseWriter, r *http.Request) {
		if sess, ok := middleware.GetSessionFromContext(r.Context()); ok && sess != nil {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"user_name": sess.UserName, "avatar_url": sess.AvatarURL})
			return
		}
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "session not found"})
	})

	// Optional: provide a random character as a quick preview if session isn't yet populated on first load
	mux.HandleFunc("/random-character", func(w http.ResponseWriter, r *http.Request) {
		char, err := sessionService.AvatarRandomPreview(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "failed to get character"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"name": char.Name, "image": char.Image})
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
