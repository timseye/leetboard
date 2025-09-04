package services

import (
	"context"
	"time"

	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/ports"
)

type CommentService struct {
	commentRepo ports.CommentRepository
}

func NewCommentService(repo ports.CommentRepository) *CommentService {
	return &CommentService{commentRepo: repo}
}

func (s *CommentService) CreateComment(ctx context.Context, comment *entities.Comment) error {
	comment.CreatedAt = time.Now()
	return s.commentRepo.Create(ctx, comment)
}

func (s *CommentService) GetCommentsByPostID(ctx context.Context, postID int) ([]*entities.Comment, error) {
	return s.commentRepo.GetByPostID(ctx, postID)
}
