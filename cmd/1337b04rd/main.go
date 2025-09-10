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

// Config holds application configuration
type Config struct {
	Port  string
	DbURL string
}

// parseFlags parses command line flags and returns configuration
func parseFlags() *Config {
	var config Config
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "hacker board\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n  1337b04rd [--port <N>]  \n  1337b04rd --help\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n  --help       Show this screen.\n  --port N     Port number.\n")
	}
	flag.StringVar(&config.Port, "port", "8080", "Port to run the server on")
	flag.StringVar(&config.DbURL, "db", "postgres://user:password@localhost/1337b04rd?sslmode=disable", "Database connection string")
	flag.Parse()

	if len(flag.Args()) > 0 {
		fmt.Fprintf(os.Stderr, "Error: unexpected arguments\n")
		flag.Usage()
		os.Exit(1)
	}

	return &config
}

// connectToDatabase connects to the database and waits for it to be ready
func connectToDatabase(dbURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Wait for DB to be ready (retry with backoff up to ~30s)
	deadline := time.Now().Add(30 * time.Second)
	var lastErr error
	for {
		if err := db.Ping(); err == nil {
			break
		} else {
			lastErr = err
		}
		if time.Now().After(deadline) {
			db.Close()
			return nil, fmt.Errorf("failed to ping database: %w", lastErr)
		}
		time.Sleep(1 * time.Second)
	}

	return db, nil
}

// applySchema applies database schema if schema.sql file is present
func applySchema(db *sql.DB) error {
	if _, err := os.Stat("schema.sql"); err == nil {
		if schemaBytes, err := os.ReadFile("schema.sql"); err == nil {
			if _, err := db.Exec(string(schemaBytes)); err != nil {
				return fmt.Errorf("failed to apply schema: %w", err)
			}
		} else {
			slog.Warn("schema.sql present but unreadable", "error", err)
		}
	} else if !os.IsNotExist(err) {
		slog.Warn("Could not stat schema.sql", "error", err)
	}
	return nil
}

// initializeStorage creates storage directory and S3 adapter with buckets
func initializeStorage() (*adapters.S3Adapter, error) {
	storageDir := "./storage"
	if err := os.MkdirAll(storageDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	s3Adapter := adapters.NewS3Adapter(storageDir)

	// Create buckets
	if err := s3Adapter.CreateBucket("posts"); err != nil {
		return nil, fmt.Errorf("failed to create posts bucket: %w", err)
	}
	if err := s3Adapter.CreateBucket("comments"); err != nil {
		return nil, fmt.Errorf("failed to create comments bucket: %w", err)
	}

	return s3Adapter, nil
}

// createAdapters creates all the infrastructure adapters
func createAdapters(db *sql.DB, s3Adapter *adapters.S3Adapter) (
	*adapters.PostAdapter,
	*adapters.CommentAdapter,
	*adapters.SessionAdapter,
	*adapters.RickAndMortyAdapter,
) {
	postAdapter := adapters.NewPostAdapter(db)
	commentAdapter := adapters.NewCommentAdapter(db)
	sessionAdapter := adapters.NewSessionAdapter(db)
	avatarAdapter := adapters.NewRickAndMortyAdapter()

	return postAdapter, commentAdapter, sessionAdapter, avatarAdapter
}

// createServices creates all the domain services
func createServices(
	postAdapter *adapters.PostAdapter,
	commentAdapter *adapters.CommentAdapter,
	sessionAdapter *adapters.SessionAdapter,
	avatarAdapter *adapters.RickAndMortyAdapter,
) (
	*services.PostService,
	*services.CommentService,
	*services.SessionService,
) {
	postService := services.NewPostService(postAdapter, commentAdapter)
	commentService := services.NewCommentService(commentAdapter)
	sessionService := services.NewSessionService(sessionAdapter, avatarAdapter)

	return postService, commentService, sessionService
}

func main() {
	config := parseFlags()

	// Connect to database
	db, err := connectToDatabase(config.DbURL)
	if err != nil {
		slog.Error("Database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Apply schema
	if err := applySchema(db); err != nil {
		slog.Error("Schema application failed", "error", err)
		os.Exit(1)
	}

	// Initialize storage
	s3Adapter, err := initializeStorage()
	if err != nil {
		slog.Error("Storage initialization failed", "error", err)
		os.Exit(1)
	}

	// Create adapters
	postAdapter, commentAdapter, sessionAdapter, avatarAdapter := createAdapters(db, s3Adapter)

	// Create services
	postService, commentService, sessionService := createServices(
		postAdapter, commentAdapter, sessionAdapter, avatarAdapter,
	)

	// Create middleware
	sessionMiddleware := middleware.NewSessionMiddleware(sessionService)

	// Create and run server
	server := ui.NewServer(postService, commentService, sessionService, s3Adapter, sessionMiddleware)
	server.Run(config.Port)
}
