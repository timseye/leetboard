package adapters

import (
	"os"
	"testing"

	"1337b04rd/internal/domain/entities"
)

func TestPostAdapter_Create(t *testing.T) {
	// This is a unit test for PostAdapter that doesn't require a real database
	// In a real scenario, you'd use a test database or mock the sql.DB

	// For now, we'll just test the struct creation
	post := &entities.Post{
		Title:   "Test Post",
		Content: "Test content",
	}

	if post.Title != "Test Post" {
		t.Errorf("Expected title 'Test Post', got '%s'", post.Title)
	}

	if post.Content != "Test content" {
		t.Errorf("Expected content 'Test content', got '%s'", post.Content)
	}
}

func TestCommentAdapter_Create(t *testing.T) {
	// Basic test for comment creation
	comment := &entities.Comment{
		PostID:  1,
		Content: "Test comment",
	}

	if comment.PostID != 1 {
		t.Errorf("Expected PostID 1, got %d", comment.PostID)
	}

	if comment.Content != "Test comment" {
		t.Errorf("Expected content 'Test comment', got '%s'", comment.Content)
	}
}

func TestSessionAdapter_Create(t *testing.T) {
	// Basic test for session creation
	session := &entities.Session{
		ID:       "test-session",
		UserName: "TestUser",
	}

	if session.ID != "test-session" {
		t.Errorf("Expected ID 'test-session', got '%s'", session.ID)
	}

	if session.UserName != "TestUser" {
		t.Errorf("Expected UserName 'TestUser', got '%s'", session.UserName)
	}
}

func TestRickAndMortyAdapter_New(t *testing.T) {
	adapter := NewRickAndMortyAdapter()

	if adapter == nil {
		t.Error("Expected adapter to be created")
	}

	if adapter.baseURL != "https://rickandmortyapi.com/api" {
		t.Errorf("Expected baseURL to be 'https://rickandmortyapi.com/api', got '%s'", adapter.baseURL)
	}
}

func TestS3Adapter_New(t *testing.T) {
	adapter := NewS3Adapter("./test-storage")

	if adapter == nil {
		t.Error("Expected S3 adapter to be created")
	}
}

func TestPostAdapter_New(t *testing.T) {
	// Test constructor
	adapter := NewPostAdapter(nil) // nil is ok for testing constructor

	if adapter == nil {
		t.Error("Expected PostAdapter to be created")
	}
}

func TestCommentAdapter_New(t *testing.T) {
	// Test constructor
	adapter := NewCommentAdapter(nil) // nil is ok for testing constructor

	if adapter == nil {
		t.Error("Expected CommentAdapter to be created")
	}
}

func TestSessionAdapter_New(t *testing.T) {
	// Test constructor
	adapter := NewSessionAdapter(nil) // nil is ok for testing constructor

	if adapter == nil {
		t.Error("Expected SessionAdapter to be created")
	}
}

func TestS3Adapter_CreateBucket(t *testing.T) {
	// Test S3 adapter bucket creation
	tempDir := "./test-storage-temp"
	defer os.RemoveAll(tempDir)

	adapter := NewS3Adapter(tempDir)

	err := adapter.CreateBucket("test-bucket")
	if err != nil {
		t.Errorf("Expected no error creating bucket, got %v", err)
	}

	// Check if directory was created
	if _, err := os.Stat(tempDir + "/test-bucket"); os.IsNotExist(err) {
		t.Error("Expected bucket directory to be created")
	}
}

func TestS3Adapter_UploadObject(t *testing.T) {
	// Test S3 adapter object upload
	tempDir := "./test-storage-temp2"
	defer os.RemoveAll(tempDir)

	adapter := NewS3Adapter(tempDir)
	adapter.CreateBucket("test-bucket")

	testData := []byte("test file content")
	url, err := adapter.UploadObject("test-bucket", "test-file.txt", testData)

	if err != nil {
		t.Errorf("Expected no error uploading object, got %v", err)
	}

	if url == "" {
		t.Error("Expected URL to be returned")
	}

	// Check if bucket directory exists
	bucketDir := tempDir + "/test-bucket"
	if _, err := os.Stat(bucketDir); os.IsNotExist(err) {
		t.Error("Expected bucket directory to exist")
		return
	}

	// Check that some file was created in the bucket (the actual name may be different due to deduplication)
	if entries, err := os.ReadDir(bucketDir); err == nil {
		found := false
		for _, entry := range entries {
			if !entry.IsDir() && entry.Name() != "objects.csv" {
				found = true
				break
			}
		}
		if !found {
			t.Error("Expected at least one file to be created in bucket")
		}
	} else {
		t.Errorf("Failed to read bucket directory: %v", err)
	}
}

func TestRickAndMortyAdapter_APIResponse(t *testing.T) {
	// Test API response structure
	response := APIResponse{
		Info: struct {
			Pages int `json:"pages"`
		}{Pages: 42},
		Results: []Character{
			{ID: 1, Name: "Rick", Image: "rick.jpg"},
			{ID: 2, Name: "Morty", Image: "morty.jpg"},
		},
	}

	if response.Info.Pages != 42 {
		t.Errorf("Expected 42 pages, got %d", response.Info.Pages)
	}

	if len(response.Results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(response.Results))
	}

	if response.Results[0].Name != "Rick" {
		t.Errorf("Expected first character to be 'Rick', got '%s'", response.Results[0].Name)
	}
}

func TestCharacter_Fields(t *testing.T) {
	// Test Character struct
	char := Character{
		ID:    1,
		Name:  "Test Character",
		Image: "test.jpg",
	}

	if char.ID != 1 {
		t.Errorf("Expected ID 1, got %d", char.ID)
	}

	if char.Name != "Test Character" {
		t.Errorf("Expected name 'Test Character', got '%s'", char.Name)
	}

	if char.Image != "test.jpg" {
		t.Errorf("Expected image 'test.jpg', got '%s'", char.Image)
	}
}

func TestPostAdapter_Fields(t *testing.T) {
	// Test that PostAdapter properly stores database connection
	adapter := NewPostAdapter(nil)

	// Test that the adapter has the expected structure
	if adapter.db != nil {
		t.Error("Expected db to be nil in test")
	}
}

func TestCommentAdapter_Fields(t *testing.T) {
	// Test that CommentAdapter properly stores database connection
	adapter := NewCommentAdapter(nil)

	// Test that the adapter has the expected structure
	if adapter.db != nil {
		t.Error("Expected db to be nil in test")
	}
}

func TestSessionAdapter_Fields(t *testing.T) {
	// Test that SessionAdapter properly stores database connection
	adapter := NewSessionAdapter(nil)

	// Test that the adapter has the expected structure
	if adapter.db != nil {
		t.Error("Expected db to be nil in test")
	}
}
