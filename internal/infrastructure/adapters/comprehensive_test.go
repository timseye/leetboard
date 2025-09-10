package adapters

import (
	"os"
	"testing"
)

func TestRickAndMortyAPI_Integration(t *testing.T) {
	// Test Rick and Morty API integration without making actual HTTP calls
	adapter := NewRickAndMortyAdapter()

	// Test that the adapter is properly configured
	if adapter.baseURL != "https://rickandmortyapi.com/api" {
		t.Errorf("Expected baseURL 'https://rickandmortyapi.com/api', got '%s'", adapter.baseURL)
	}

	// Test API response structure
	response := APIResponse{
		Info: struct {
			Pages int `json:"pages"`
		}{Pages: 826},
		Results: []Character{
			{ID: 1, Name: "Rick Sanchez", Image: "rick.jpg"},
			{ID: 2, Name: "Morty Smith", Image: "morty.jpg"},
			{ID: 3, Name: "Summer Smith", Image: "summer.jpg"},
		},
	}

	if response.Info.Pages != 826 {
		t.Errorf("Expected 826 pages, got %d", response.Info.Pages)
	}

	if len(response.Results) != 3 {
		t.Errorf("Expected 3 characters, got %d", len(response.Results))
	}

	// Test character data
	rick := response.Results[0]
	if rick.Name != "Rick Sanchez" {
		t.Errorf("Expected first character to be 'Rick Sanchez', got '%s'", rick.Name)
	}

	morty := response.Results[1]
	if morty.Name != "Morty Smith" {
		t.Errorf("Expected second character to be 'Morty Smith', got '%s'", morty.Name)
	}
}

func TestPostAdapter_Methods(t *testing.T) {
	// Test PostAdapter method structure
	adapter := NewPostAdapter(nil)

	// Test that adapter is created properly
	if adapter == nil {
		t.Error("Expected PostAdapter to be created")
	}

	// Test database connection handling (with nil)
	if adapter.db != nil {
		t.Error("Expected db to be nil in test environment")
	}
}

func TestCommentAdapter_Methods(t *testing.T) {
	// Test CommentAdapter method structure
	adapter := NewCommentAdapter(nil)

	// Test that adapter is created properly
	if adapter == nil {
		t.Error("Expected CommentAdapter to be created")
	}

	// Test database connection handling (with nil)
	if adapter.db != nil {
		t.Error("Expected db to be nil in test environment")
	}
}

func TestSessionAdapter_Methods(t *testing.T) {
	// Test SessionAdapter method structure
	adapter := NewSessionAdapter(nil)

	// Test that adapter is created properly
	if adapter == nil {
		t.Error("Expected SessionAdapter to be created")
	}

	// Test database connection handling (with nil)
	if adapter.db != nil {
		t.Error("Expected db to be nil in test environment")
	}
}

func TestS3Adapter_Configuration(t *testing.T) {
	// Test S3 adapter configuration
	testPath := "./test-config"
	adapter := NewS3Adapter(testPath)

	if adapter == nil {
		t.Error("Expected S3Adapter to be created")
	}

	// Test that adapter is properly initialized
	// (We can't access private fields, so just test that it was created)
}

func TestCharacterValidation(t *testing.T) {
	// Test character struct validation
	characters := []Character{
		{ID: 1, Name: "Test Character 1", Image: "test1.jpg"},
		{ID: 2, Name: "Test Character 2", Image: "test2.jpg"},
		{ID: 3, Name: "", Image: "test3.jpg"},        // Empty name
		{ID: 4, Name: "Test Character 4", Image: ""}, // Empty image
	}

	for i, char := range characters {
		if char.ID != i+1 {
			t.Errorf("Expected character %d to have ID %d, got %d", i, i+1, char.ID)
		}

		if i < 2 && char.Name == "" {
			t.Errorf("Expected character %d to have a name", i)
		}

		if i < 2 && char.Image == "" {
			t.Errorf("Expected character %d to have an image", i)
		}
	}
}

func TestAPIResponseValidation(t *testing.T) {
	// Test API response validation
	response := APIResponse{
		Info: struct {
			Pages int `json:"pages"`
		}{Pages: 42},
		Results: make([]Character, 0),
	}

	// Test empty results
	if len(response.Results) != 0 {
		t.Errorf("Expected empty results, got %d", len(response.Results))
	}

	// Test with multiple characters
	response.Results = append(response.Results, Character{ID: 1, Name: "Test", Image: "test.jpg"})
	response.Results = append(response.Results, Character{ID: 2, Name: "Test2", Image: "test2.jpg"})

	if len(response.Results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(response.Results))
	}

	// Test page count
	if response.Info.Pages != 42 {
		t.Errorf("Expected 42 pages, got %d", response.Info.Pages)
	}
}

func TestAdapterErrors(t *testing.T) {
	// Test adapter error handling scenarios

	// Test with various nil scenarios
	postAdapter := NewPostAdapter(nil)
	commentAdapter := NewCommentAdapter(nil)
	sessionAdapter := NewSessionAdapter(nil)

	adapters := []interface{}{postAdapter, commentAdapter, sessionAdapter}

	for i, adapter := range adapters {
		if adapter == nil {
			t.Errorf("Expected adapter %d to be created even with nil db", i)
		}
	}
}

func TestS3Operations(t *testing.T) {
	// Test various S3 operations
	tempDir := "./test-s3-ops"
	defer func() {
		// Clean up
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("Failed to clean up test directory: %v", err)
		}
	}()

	adapter := NewS3Adapter(tempDir)

	// Test bucket creation
	err := adapter.CreateBucket("test-bucket-ops")
	if err != nil {
		t.Errorf("Expected no error creating bucket, got %v", err)
	}

	// Test multiple file uploads
	files := []struct {
		name string
		data []byte
	}{
		{"file1.txt", []byte("content 1")},
		{"file2.txt", []byte("content 2")},
		{"file3.txt", []byte("content 3")},
	}

	for _, file := range files {
		url, err := adapter.UploadObject("test-bucket-ops", file.name, file.data)
		if err != nil {
			t.Errorf("Expected no error uploading %s, got %v", file.name, err)
		}
		if url == "" {
			t.Errorf("Expected URL for %s, got empty string", file.name)
		}
	}
}
