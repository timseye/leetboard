package services

import (
	"context"
	"testing"
	"time"

	"1337b04rd/internal/domain/entities"
)

// MockPostRepository is a mock implementation of PostRepository for testing
type MockPostRepository struct {
	posts  []entities.Post
	nextID int
}

func NewMockPostRepository() *MockPostRepository {
	return &MockPostRepository{
		posts:  make([]entities.Post, 0),
		nextID: 1,
	}
}

func (m *MockPostRepository) Create(ctx context.Context, post *entities.Post) error {
	post.ID = m.nextID
	m.nextID++
	post.CreatedAt = time.Now()
	m.posts = append(m.posts, *post)
	return nil
}

func (m *MockPostRepository) GetByID(ctx context.Context, id int) (*entities.Post, error) {
	for _, post := range m.posts {
		if post.ID == id {
			return &post, nil
		}
	}
	return nil, nil
}

func (m *MockPostRepository) GetAll(ctx context.Context) ([]*entities.Post, error) {
	result := make([]*entities.Post, 0)
	for i := range m.posts {
		if m.posts[i].DeletedAt == nil {
			result = append(result, &m.posts[i])
		}
	}
	return result, nil
}

func (m *MockPostRepository) GetAllIncludingDeleted(ctx context.Context) ([]*entities.Post, error) {
	result := make([]*entities.Post, 0)
	for i := range m.posts {
		result = append(result, &m.posts[i])
	}
	return result, nil
}

func (m *MockPostRepository) Delete(ctx context.Context, id int) error {
	for i := range m.posts {
		if m.posts[i].ID == id {
			now := time.Now()
			m.posts[i].DeletedAt = &now
			break
		}
	}
	return nil
}

// MockCommentRepository is a mock implementation of CommentRepository for testing
type MockCommentRepository struct {
	comments []entities.Comment
	nextID   int
}

func NewMockCommentRepository() *MockCommentRepository {
	return &MockCommentRepository{
		comments: make([]entities.Comment, 0),
		nextID:   1,
	}
}

func (m *MockCommentRepository) Create(ctx context.Context, comment *entities.Comment) error {
	comment.ID = m.nextID
	m.nextID++
	comment.CreatedAt = time.Now()
	m.comments = append(m.comments, *comment)
	return nil
}

func (m *MockCommentRepository) GetByPostID(ctx context.Context, postID int) ([]*entities.Comment, error) {
	result := make([]*entities.Comment, 0)
	for i := range m.comments {
		if m.comments[i].PostID == postID {
			result = append(result, &m.comments[i])
		}
	}
	return result, nil
}

// Tests for PostService
func TestPostService_CreatePost(t *testing.T) {
	postRepo := NewMockPostRepository()
	commentRepo := NewMockCommentRepository()
	service := NewPostService(postRepo, commentRepo)

	post := &entities.Post{
		Title:   "Test Post",
		Content: "Test content",
	}

	err := service.CreatePost(context.Background(), post)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if post.ID == 0 {
		t.Error("Expected post ID to be set")
	}

	if post.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}
}

func TestPostService_GetAllPosts(t *testing.T) {
	postRepo := NewMockPostRepository()
	commentRepo := NewMockCommentRepository()
	service := NewPostService(postRepo, commentRepo)

	// Create test posts
	post1 := &entities.Post{Title: "Post 1", Content: "Content 1"}
	post2 := &entities.Post{Title: "Post 2", Content: "Content 2"}

	service.CreatePost(context.Background(), post1)
	service.CreatePost(context.Background(), post2)

	posts, err := service.GetAllPosts(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(posts) != 2 {
		t.Errorf("Expected 2 posts, got %d", len(posts))
	}
}

func TestPostService_GetPostByID(t *testing.T) {
	postRepo := NewMockPostRepository()
	commentRepo := NewMockCommentRepository()
	service := NewPostService(postRepo, commentRepo)

	// Create test post
	post := &entities.Post{Title: "Test Post", Content: "Test content"}
	service.CreatePost(context.Background(), post)

	retrievedPost, err := service.GetPostByID(context.Background(), post.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if retrievedPost == nil {
		t.Fatal("Expected post to be found")
	}

	if retrievedPost.Title != "Test Post" {
		t.Errorf("Expected title 'Test Post', got '%s'", retrievedPost.Title)
	}
}

func TestPostService_GetAllPostsIncludingDeleted(t *testing.T) {
	postRepo := NewMockPostRepository()
	commentRepo := NewMockCommentRepository()
	service := NewPostService(postRepo, commentRepo)

	// Create and delete a post
	post1 := &entities.Post{Title: "Post 1", Content: "Content 1"}
	post2 := &entities.Post{Title: "Post 2", Content: "Content 2"}

	service.CreatePost(context.Background(), post1)
	service.CreatePost(context.Background(), post2)

	postRepo.Delete(context.Background(), post1.ID)

	allPosts, err := service.GetAllPostsIncludingDeleted(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(allPosts) != 2 {
		t.Errorf("Expected 2 posts including deleted, got %d", len(allPosts))
	}

	activePosts, err := service.GetAllPosts(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(activePosts) != 1 {
		t.Errorf("Expected 1 active post, got %d", len(activePosts))
	}
}

func TestPostService_DeleteExpiredPosts(t *testing.T) {
	postRepo := NewMockPostRepository()
	commentRepo := NewMockCommentRepository()
	service := NewPostService(postRepo, commentRepo)

	// Create a post that should be deleted (older than 10 minutes with no comments)
	oldPost := &entities.Post{Title: "Old Post", Content: "Old content"}
	service.CreatePost(context.Background(), oldPost)

	// Manually set creation time to more than 10 minutes ago
	for i := range postRepo.posts {
		if postRepo.posts[i].ID == oldPost.ID {
			postRepo.posts[i].CreatedAt = time.Now().Add(-11 * time.Minute)
		}
	}

	// Run cleanup
	err := service.DeleteExpiredPosts(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Check that old post was deleted
	post, err := service.GetPostByID(context.Background(), oldPost.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if post != nil && post.DeletedAt == nil {
		t.Error("Expected old post to be deleted")
	}
}

// Tests for CommentService
func TestCommentService_CreateComment(t *testing.T) {
	commentRepo := NewMockCommentRepository()
	service := NewCommentService(commentRepo)

	comment := &entities.Comment{
		PostID:  1,
		Content: "Test comment",
	}

	err := service.CreateComment(context.Background(), comment)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if comment.ID == 0 {
		t.Error("Expected comment ID to be set")
	}

	if comment.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}
}

func TestCommentService_GetCommentsByPostID(t *testing.T) {
	commentRepo := NewMockCommentRepository()
	service := NewCommentService(commentRepo)

	// Create test comments
	comment1 := &entities.Comment{PostID: 1, Content: "Comment 1"}
	comment2 := &entities.Comment{PostID: 1, Content: "Comment 2"}
	comment3 := &entities.Comment{PostID: 2, Content: "Comment 3"}

	service.CreateComment(context.Background(), comment1)
	service.CreateComment(context.Background(), comment2)
	service.CreateComment(context.Background(), comment3)

	comments, err := service.GetCommentsByPostID(context.Background(), 1)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(comments) != 2 {
		t.Errorf("Expected 2 comments for post 1, got %d", len(comments))
	}
}
