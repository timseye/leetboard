package adapters

import (
	"1337b04rd/internal/domain/entities"
	"context"
	"database/sql"
)

// PostAdapter implements PostRepository
type PostAdapter struct {
	db *sql.DB
}

func NewPostAdapter(db *sql.DB) *PostAdapter {
	return &PostAdapter{db: db}
}

func (p *PostAdapter) Create(ctx context.Context, post *entities.Post) error {
	query := `INSERT INTO posts (title, content, image_url, created_at) VALUES ($1, $2, $3, $4) RETURNING id`
	return p.db.QueryRowContext(ctx, query, post.Title, post.Content, post.ImageURL, post.CreatedAt).Scan(&post.ID)
}

func (p *PostAdapter) GetByID(ctx context.Context, id int) (*entities.Post, error) {
	query := `SELECT id, title, content, image_url, created_at, deleted_at FROM posts WHERE id = $1`
	row := p.db.QueryRowContext(ctx, query, id)
	post := &entities.Post{}
	err := row.Scan(&post.ID, &post.Title, &post.Content, &post.ImageURL, &post.CreatedAt, &post.DeletedAt)
	if err != nil {
		return nil, err
	}
	return post, nil
}

func (p *PostAdapter) GetAll(ctx context.Context) ([]*entities.Post, error) {
	query := `SELECT id, title, content, image_url, created_at, deleted_at FROM posts WHERE deleted_at IS NULL ORDER BY created_at DESC`
	rows, err := p.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*entities.Post
	for rows.Next() {
		post := &entities.Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.ImageURL, &post.CreatedAt, &post.DeletedAt)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func (p *PostAdapter) Delete(ctx context.Context, id int) error {
	query := `UPDATE posts SET deleted_at = NOW() WHERE id = $1`
	_, err := p.db.ExecContext(ctx, query, id)
	return err
}

// CommentAdapter implements CommentRepository
type CommentAdapter struct {
	db *sql.DB
}

func NewCommentAdapter(db *sql.DB) *CommentAdapter {
	return &CommentAdapter{db: db}
}

func (c *CommentAdapter) Create(ctx context.Context, comment *entities.Comment) error {
	query := `INSERT INTO comments (post_id, content, image_url, created_at) VALUES ($1, $2, $3, $4) RETURNING id`
	return c.db.QueryRowContext(ctx, query, comment.PostID, comment.Content, comment.ImageURL, comment.CreatedAt).Scan(&comment.ID)
}

func (c *CommentAdapter) GetByPostID(ctx context.Context, postID int) ([]*entities.Comment, error) {
	query := `SELECT id, post_id, content, image_url, created_at FROM comments WHERE post_id = $1 ORDER BY created_at ASC`
	rows, err := c.db.QueryContext(ctx, query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*entities.Comment
	for rows.Next() {
		comment := &entities.Comment{}
		err := rows.Scan(&comment.ID, &comment.PostID, &comment.Content, &comment.ImageURL, &comment.CreatedAt)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, nil
}

// SessionAdapter implements SessionRepository
type SessionAdapter struct {
	db *sql.DB
}

func NewSessionAdapter(db *sql.DB) *SessionAdapter {
	return &SessionAdapter{db: db}
}

func (s *SessionAdapter) Create(ctx context.Context, session *entities.Session) error {
	query := `INSERT INTO sessions (id, user_name, avatar_url, created_at) VALUES ($1, $2, $3, $4)`
	_, err := s.db.ExecContext(ctx, query, session.ID, session.UserName, session.AvatarURL, session.CreatedAt)
	return err
}

func (s *SessionAdapter) GetByID(ctx context.Context, id string) (*entities.Session, error) {
	query := `SELECT id, user_name, avatar_url, created_at FROM sessions WHERE id = $1`
	row := s.db.QueryRowContext(ctx, query, id)
	session := &entities.Session{}
	err := row.Scan(&session.ID, &session.UserName, &session.AvatarURL, &session.CreatedAt)
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (s *SessionAdapter) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM sessions WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}
