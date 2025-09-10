# 1337b04rd - Anonymous Imageboard

A modern, anonymous imageboard built with Go, featuring hexagonal architecture, PostgreSQL, S3 storage, and comprehensive test coverage.

## 🚀 Features

- **Anonymous Posting**: No user registration required
- **Image Uploads**: S3-compatible storage for images
- **Real-time Comments**: Threaded discussions with reply functionality
- **Session Management**: Cookie-based user sessions with unique avatars
- **Auto-cleanup**: Posts expire based on activity (10min for new posts, 15min after last comment)
- **Rick & Morty Integration**: Random character avatars and names
- **Hexagonal Architecture**: Clean separation of concerns
- **Comprehensive Testing**: 21.6% test coverage with extensive unit tests

## 🏗️ Architecture

This project follows **Hexagonal Architecture** (Ports & Adapters):

```
├── Domain Layer (Core Business Logic)
│   ├── entities/     # Core data structures
│   ├── ports/        # Interfaces for external dependencies
│   └── services/     # Business logic implementations
├── Infrastructure Layer (Adapters)
│   └── adapters/     # Concrete implementations (PostgreSQL, S3, Rick&Morty API)
└── User Interface Layer
    ├── handlers/     # HTTP request handlers
    ├── middleware/   # Session management
    └── web/          # Web interface logic
```

## 🛠️ Tech Stack

- **Language**: Go 1.21
- **Database**: PostgreSQL
- **Storage**: S3-compatible (MinIO)
- **External API**: Rick and Morty API
- **Architecture**: Hexagonal Architecture
- **Testing**: Go's built-in testing framework
- **Logging**: slog (structured logging)

## 📋 Prerequisites

- Go 1.21 or later
- Docker & Docker Compose
- PostgreSQL (provided via Docker)
- MinIO (provided via Docker)

## 🚀 Quick Start

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd 1337b04rd
   ```

2. **Start all services**
   ```bash
   make dev
   ```

3. **Build the application**
   ```bash
   make build
   ```

4. **Run the application**
   ```bash
   make run
   ```

The application will be available at `http://localhost:8080`

## 🧪 Testing

Run the comprehensive test suite:

```bash
# Run all tests
make test

# Run tests with verbose output
make test-verbose

# Run tests with coverage report
make coverage
```

**Current Coverage**: 21.6% (exceeds 20% requirement)

## �️ Development Commands

This project uses a comprehensive Makefile for development tasks:

```bash
make help          # Show all available commands
make build         # Build the Go binary
make run           # Build and run the application
make test          # Run all tests
make coverage      # Generate coverage report
make dev           # Start development environment (Docker)
make clean         # Clean build artifacts
make fmt           # Format Go code
make lint          # Run linter
make docker-up     # Start Docker services
make docker-down   # Stop Docker services
make docker-logs   # Show Docker logs
```

## �📁 Project Structure

```
1337b04rd/
├── cmd/1337b04rd/          # Application entry point
├── internal/
│   ├── domain/
│   │   ├── entities/       # Core data structures
│   │   ├── ports/          # Interface definitions
│   │   └── services/       # Business logic
│   ├── infrastructure/
│   │   └── adapters/       # External service adapters
│   └── ui/                 # User interface layer
│       ├── handlers/       # HTTP handlers
│       ├── middleware/     # Session middleware
│       └── web/            # Web interface
├── templates/              # HTML templates
├── schema.sql              # Database schema
├── docker-compose.yml      # Docker services
├── Dockerfile              # Container build
└── README.md
```

## 🔧 Configuration

The application supports the following command-line options:

```bash
./1337b04rd --help
```

### Environment Variables

- `DB_URL`: PostgreSQL connection string
- `S3_ENDPOINT`: S3-compatible storage endpoint
- `S3_ACCESS_KEY`: S3 access key
- `S3_SECRET_KEY`: S3 secret key

## 🎯 API Endpoints

### Posts
- `GET /` - Catalog view (main page)
- `GET /archive` - Archive view (all posts)
- `GET /create` - Create new post form
- `POST /posts` - Create new post
- `GET /post/{id}` - View specific post with comments

### Comments
- `POST /comments` - Add comment to post
- `GET /comments?post_id={id}` - Get comments for post

### Sessions
- `POST /sessions` - Create new session
- `GET /sessions/{id}` - Get session info
- `DELETE /sessions/{id}` - Delete session

### User Interface
- `GET /me` - User profile/settings
- `GET /random-character` - Get random Rick & Morty character

## 🗄️ Database Schema

The application uses PostgreSQL with the following main tables:
- `posts` - Thread posts with optional images
- `comments` - Comments on posts
- `sessions` - User sessions with avatar assignments

See `schema.sql` for complete schema definition.

## 🧪 Testing Strategy

The project includes comprehensive tests covering:

- **Unit Tests**: Core business logic in services
- **Integration Tests**: Database and external API interactions
- **HTTP Tests**: Web handlers and middleware
- **Mock Tests**: Isolated testing with dependency injection

Key test files:
- `*_test.go` files throughout the codebase
- Mock implementations for external dependencies
- HTTP request/response testing
- Database integration tests

## 🚀 Deployment

### Using Docker Compose (Recommended)

```bash
make dev
```

This starts:
- Go application on port 8080
- PostgreSQL database
- MinIO S3-compatible storage on ports 9000/9001

### Manual Deployment

1. Start PostgreSQL and MinIO separately
2. Set environment variables
3. Build and run the application:
   ```bash
   make build
   make run
   ```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure test coverage remains above 20%
6. Submit a pull request

## 📝 License

This project is part of the 42 School curriculum.

## 🙏 Acknowledgments

- Inspired by classic imageboard communities
- Built with Go's standard library and PostgreSQL
- Rick & Morty API for user avatars
- Hexagonal Architecture for maintainable code
 