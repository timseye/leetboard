package services

import (
	"context"
	"time"

	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/ports"
)

type PostService struct {
	postRepo    ports.PostRepository
	commentRepo ports.CommentRepository
}

func NewPostService(postRepo ports.PostRepository, commentRepo ports.CommentRepository) *PostService {
	return &PostService{postRepo: postRepo, commentRepo: commentRepo}
}

func (s *PostService) CreatePost(ctx context.Context, post *entities.Post) error {
	post.CreatedAt = time.Now()
	return s.postRepo.Create(ctx, post)
}

func (s *PostService) GetAllPosts(ctx context.Context) ([]*entities.Post, error) {
	return s.postRepo.GetAll(ctx)
}

func (s *PostService) GetAllPostsIncludingDeleted(ctx context.Context) ([]*entities.Post, error) {
	return s.postRepo.GetAllIncludingDeleted(ctx)
}

func (s *PostService) GetPostByID(ctx context.Context, id int) (*entities.Post, error) {
	return s.postRepo.GetByID(ctx, id)
}

func (s *PostService) DeleteExpiredPosts(ctx context.Context) error {
	now := time.Now()
	tenMinsAgo := now.Add(-10 * time.Minute)
	fifteenMinsAgo := now.Add(-15 * time.Minute)

	posts, err := s.postRepo.GetAll(ctx)
	if err != nil {
		return err
	}

	for _, post := range posts {
		if post.DeletedAt != nil {
			continue
		}

		comments, err := s.commentRepo.GetByPostID(ctx, post.ID)
		if err != nil {
			return err
		}

		var lastActivity time.Time
		if len(comments) > 0 {
			// Find the latest comment
			for _, comment := range comments {
				if comment.CreatedAt.After(lastActivity) {
					lastActivity = comment.CreatedAt
				}
			}
			// Delete if last activity > 15 mins ago
			if lastActivity.Before(fifteenMinsAgo) {
				s.postRepo.Delete(ctx, post.ID)
			}
		} else {
			// No comments, delete if created > 10 mins ago
			if post.CreatedAt.Before(tenMinsAgo) {
				s.postRepo.Delete(ctx, post.ID)
			}
		}
	}
	return nil
}
