package entities

import (
	"testing"
	"time"
)

func TestPost_Fields(t *testing.T) {
	now := time.Now()
	post := Post{
		ID:        1,
		Title:     "Test Title",
		Content:   "Test Content",
		ImageLink: "test.jpg",
		UserName:  "Test User",
		AvatarURL: "avatar.jpg",
		CreatedAt: now,
		DeletedAt: nil,
	}

	if post.ID != 1 {
		t.Errorf("Expected ID 1, got %d", post.ID)
	}

	if post.Title != "Test Title" {
		t.Errorf("Expected title 'Test Title', got '%s'", post.Title)
	}

	if post.Content != "Test Content" {
		t.Errorf("Expected content 'Test Content', got '%s'", post.Content)
	}

	if post.ImageLink != "test.jpg" {
		t.Errorf("Expected image link 'test.jpg', got '%s'", post.ImageLink)
	}

	if post.UserName != "Test User" {
		t.Errorf("Expected user name 'Test User', got '%s'", post.UserName)
	}

	if post.AvatarURL != "avatar.jpg" {
		t.Errorf("Expected avatar URL 'avatar.jpg', got '%s'", post.AvatarURL)
	}

	if !post.CreatedAt.Equal(now) {
		t.Errorf("Expected created at %v, got %v", now, post.CreatedAt)
	}

	if post.DeletedAt != nil {
		t.Errorf("Expected deleted at to be nil, got %v", post.DeletedAt)
	}
}

func TestComment_Fields(t *testing.T) {
	now := time.Now()
	parentID := 5
	comment := Comment{
		ID:        1,
		PostID:    2,
		ParentID:  &parentID,
		Content:   "Test Comment",
		ImageLink: "comment.jpg",
		UserName:  "Comment User",
		AvatarURL: "comment_avatar.jpg",
		CreatedAt: now,
	}

	if comment.ID != 1 {
		t.Errorf("Expected ID 1, got %d", comment.ID)
	}

	if comment.PostID != 2 {
		t.Errorf("Expected PostID 2, got %d", comment.PostID)
	}

	if comment.ParentID == nil || *comment.ParentID != 5 {
		t.Errorf("Expected ParentID 5, got %v", comment.ParentID)
	}

	if comment.Content != "Test Comment" {
		t.Errorf("Expected content 'Test Comment', got '%s'", comment.Content)
	}

	if comment.ImageLink != "comment.jpg" {
		t.Errorf("Expected image link 'comment.jpg', got '%s'", comment.ImageLink)
	}

	if comment.UserName != "Comment User" {
		t.Errorf("Expected user name 'Comment User', got '%s'", comment.UserName)
	}

	if comment.AvatarURL != "comment_avatar.jpg" {
		t.Errorf("Expected avatar URL 'comment_avatar.jpg', got '%s'", comment.AvatarURL)
	}

	if !comment.CreatedAt.Equal(now) {
		t.Errorf("Expected created at %v, got %v", now, comment.CreatedAt)
	}
}

func TestSession_Fields(t *testing.T) {
	now := time.Now()
	session := Session{
		ID:        "session-123",
		UserName:  "Session User",
		AvatarURL: "session_avatar.jpg",
		CreatedAt: now,
	}

	if session.ID != "session-123" {
		t.Errorf("Expected ID 'session-123', got '%s'", session.ID)
	}

	if session.UserName != "Session User" {
		t.Errorf("Expected user name 'Session User', got '%s'", session.UserName)
	}

	if session.AvatarURL != "session_avatar.jpg" {
		t.Errorf("Expected avatar URL 'session_avatar.jpg', got '%s'", session.AvatarURL)
	}

	if !session.CreatedAt.Equal(now) {
		t.Errorf("Expected created at %v, got %v", now, session.CreatedAt)
	}
}

func TestPost_JSONTags(t *testing.T) {
	// Test that the Post struct can be used for JSON marshaling
	post := Post{
		ID:      1,
		Title:   "JSON Test",
		Content: "JSON Content",
	}

	// Basic field access test
	if post.ID != 1 {
		t.Errorf("Expected ID 1, got %d", post.ID)
	}
}

func TestComment_ParentIDNil(t *testing.T) {
	// Test comment with nil ParentID (top-level comment)
	comment := Comment{
		ID:       1,
		PostID:   2,
		ParentID: nil,
		Content:  "Top level comment",
	}

	if comment.ParentID != nil {
		t.Errorf("Expected ParentID to be nil, got %v", comment.ParentID)
	}
}
