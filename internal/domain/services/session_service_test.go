package services

import (
	"context"
	"testing"

	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/ports"
)

// MockSessionRepository is a mock implementation for testing
type MockSessionRepository struct {
	sessions map[string]*entities.Session
}

func NewMockSessionRepository() *MockSessionRepository {
	return &MockSessionRepository{
		sessions: make(map[string]*entities.Session),
	}
}

func (m *MockSessionRepository) Create(ctx context.Context, session *entities.Session) error {
	m.sessions[session.ID] = session
	return nil
}

func (m *MockSessionRepository) GetByID(ctx context.Context, id string) (*entities.Session, error) {
	if session, exists := m.sessions[id]; exists {
		return session, nil
	}
	return nil, nil
}

func (m *MockSessionRepository) Delete(ctx context.Context, id string) error {
	delete(m.sessions, id)
	return nil
}

func (m *MockSessionRepository) Update(ctx context.Context, session *entities.Session) error {
	if _, exists := m.sessions[session.ID]; exists {
		m.sessions[session.ID] = session
	}
	return nil
}

// MockAvatarProvider for testing
type MockAvatarProvider struct{}

func (m *MockAvatarProvider) GetRandomCharacter(ctx context.Context) (*ports.Character, error) {
	return &ports.Character{
		ID:    1,
		Name:  "Test Character",
		Image: "test.jpg",
	}, nil
}

func TestSessionService_CreateSession(t *testing.T) {
	repo := NewMockSessionRepository()
	avatarProvider := &MockAvatarProvider{}
	service := NewSessionService(repo, avatarProvider)

	session := &entities.Session{
		ID: "test-session",
	}

	err := service.CreateSession(context.Background(), session)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if session.UserName != "Test Character" {
		t.Errorf("Expected UserName 'Test Character', got '%s'", session.UserName)
	}

	if session.AvatarURL != "test.jpg" {
		t.Errorf("Expected AvatarURL 'test.jpg', got '%s'", session.AvatarURL)
	}
}

func TestSessionService_GetOrCreate(t *testing.T) {
	repo := NewMockSessionRepository()
	avatarProvider := &MockAvatarProvider{}
	service := NewSessionService(repo, avatarProvider)

	// Test creating a new session
	session, err := service.GetOrCreate(context.Background(), "new-session")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if session == nil {
		t.Fatal("Expected session to be created")
	}

	// Test getting existing session
	existingSession, err := service.GetOrCreate(context.Background(), "new-session")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if existingSession.ID != session.ID {
		t.Error("Expected to get the same session")
	}
}

func TestSessionService_UpdateSession(t *testing.T) {
	repo := NewMockSessionRepository()
	avatarProvider := &MockAvatarProvider{}
	service := NewSessionService(repo, avatarProvider)

	// Create a session first
	session := &entities.Session{ID: "test-session", UserName: "Original Name"}
	service.CreateSession(context.Background(), session)

	// Update the session
	session.UserName = "Updated Name"
	err := service.UpdateSession(context.Background(), session)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify the update
	updated, err := service.GetSessionByID(context.Background(), "test-session")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if updated.UserName != "Updated Name" {
		t.Errorf("Expected UserName 'Updated Name', got '%s'", updated.UserName)
	}
}

func TestSessionService_DeleteSession(t *testing.T) {
	repo := NewMockSessionRepository()
	avatarProvider := &MockAvatarProvider{}
	service := NewSessionService(repo, avatarProvider)

	// Create a session first
	session := &entities.Session{ID: "test-session"}
	service.CreateSession(context.Background(), session)

	// Delete the session
	err := service.DeleteSession(context.Background(), "test-session")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify it's deleted
	deleted, err := service.GetSessionByID(context.Background(), "test-session")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if deleted != nil {
		t.Error("Expected session to be deleted")
	}
}

func TestSessionService_AvatarRandomPreview(t *testing.T) {
	repo := NewMockSessionRepository()
	avatarProvider := &MockAvatarProvider{}
	service := NewSessionService(repo, avatarProvider)

	char, err := service.AvatarRandomPreview(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if char.Name != "Test Character" {
		t.Errorf("Expected name 'Test Character', got '%s'", char.Name)
	}

	if char.Image != "test.jpg" {
		t.Errorf("Expected image 'test.jpg', got '%s'", char.Image)
	}
}
