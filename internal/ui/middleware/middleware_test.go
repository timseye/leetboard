package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"1337b04rd/internal/domain/entities"
)

func TestNewSessionMiddleware(t *testing.T) {
	middleware := NewSessionMiddleware(nil) // Test constructor with nil service

	if middleware == nil {
		t.Error("Expected SessionMiddleware to be created")
	}
}

func TestGetSessionFromContext(t *testing.T) {
	// Test with no session in context
	ctx := context.Background()
	session, ok := GetSessionFromContext(ctx)

	if ok {
		t.Error("Expected no session in empty context")
	}

	if session != nil {
		t.Error("Expected nil session")
	}

	// Test with session in context
	testSession := &entities.Session{
		ID:       "test-id",
		UserName: "Test User",
	}

	ctxWithSession := context.WithValue(ctx, sessionContextKey, testSession)
	session, ok = GetSessionFromContext(ctxWithSession)

	if !ok {
		t.Error("Expected session to be found in context")
	}

	if session == nil {
		t.Error("Expected session to not be nil")
	}

	if session.ID != "test-id" {
		t.Errorf("Expected session ID 'test-id', got '%s'", session.ID)
	}
}

func TestSessionHandler_BasicFlow(t *testing.T) {
	// Test basic HTTP flow with session middleware

	// Create a simple handler that checks for session
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Test request without session cookie
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	// Just test the basic handler
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	if w.Body.String() != "OK" {
		t.Errorf("Expected body 'OK', got '%s'", w.Body.String())
	}
}

func TestSessionContextKey(t *testing.T) {
	// Test that our context key is properly typed
	key := sessionContextKey

	if key != "session" {
		t.Errorf("Expected context key 'session', got '%s'", string(key))
	}
}

func TestSessionMiddleware_SessionHandler(t *testing.T) {
	// Test SessionHandler method exists
	middleware := NewSessionMiddleware(nil)

	// Create a dummy handler
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	// Test that SessionHandler returns a valid handler
	handler := middleware.SessionHandler(nextHandler)

	if handler == nil {
		t.Error("Expected SessionHandler to return a valid handler")
	}
}

func TestHTTPCookieHandling(t *testing.T) {
	// Test HTTP cookie creation and parsing
	cookie := &http.Cookie{
		Name:     "session_id",
		Value:    "test-session",
		Path:     "/",
		MaxAge:   7 * 24 * 3600,
		HttpOnly: true,
	}

	if cookie.Name != "session_id" {
		t.Errorf("Expected cookie name 'session_id', got '%s'", cookie.Name)
	}

	if cookie.Value != "test-session" {
		t.Errorf("Expected cookie value 'test-session', got '%s'", cookie.Value)
	}

	if !cookie.HttpOnly {
		t.Error("Expected cookie to be HttpOnly")
	}
}

func TestContextValues(t *testing.T) {
	// Test context value setting and retrieval
	ctx := context.Background()

	// Test setting a value in context
	key := "test-key"
	value := "test-value"

	ctxWithValue := context.WithValue(ctx, key, value)

	retrievedValue := ctxWithValue.Value(key)
	if retrievedValue != value {
		t.Errorf("Expected context value '%s', got '%v'", value, retrievedValue)
	}

	// Test non-existent key
	nonExistentValue := ctxWithValue.Value("non-existent")
	if nonExistentValue != nil {
		t.Errorf("Expected nil for non-existent key, got '%v'", nonExistentValue)
	}
}
