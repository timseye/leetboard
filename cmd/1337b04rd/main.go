package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"1337b04rd/internal/domain/services"
	"1337b04rd/internal/infrastructure/adapters"
	"1337b04rd/internal/ui"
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

	// Create middleware
	sessionMiddleware := middleware.NewSessionMiddleware(sessionService)

	// Create and run server
	server := ui.NewServer(postService, commentService, sessionService, s3Adapter, sessionMiddleware)
	server.Run(port)
}
