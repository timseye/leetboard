package ports

import (
	"context"

	"1337b04rd/internal/domain/entities"
)

// PostRepository defines the interface for post operations
type PostRepository interface {
	Create(ctx context.Context, post *entities.Post) error
	GetByID(ctx context.Context, id int) (*entities.Post, error)
	GetAll(ctx context.Context) ([]*entities.Post, error)
	GetAllIncludingDeleted(ctx context.Context) ([]*entities.Post, error)
	Delete(ctx context.Context, id int) error
}

// CommentRepository defines the interface for comment operations
type CommentRepository interface {
	Create(ctx context.Context, comment *entities.Comment) error
	GetByPostID(ctx context.Context, postID int) ([]*entities.Comment, error)
}

// SessionRepository defines the interface for session operations
type SessionRepository interface {
	Create(ctx context.Context, session *entities.Session) error
	GetByID(ctx context.Context, id string) (*entities.Session, error)
	Delete(ctx context.Context, id string) error
	Update(ctx context.Context, session *entities.Session) error
}
