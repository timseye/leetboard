package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"

	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/services"
)

// contextKey prevents collisions with user-provided keys.
type contextKey string

const sessionContextKey contextKey = "session"

// SessionMiddleware now integrates with SessionService to persist sessions.
type SessionMiddleware struct {
	sessionService *services.SessionService
}

func NewSessionMiddleware(sessionService *services.SessionService) *SessionMiddleware {
	return &SessionMiddleware{sessionService: sessionService}
}

// SessionHandler ensures a session exists, stores it in request context.
func (m *SessionMiddleware) SessionHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var sess *entities.Session
		var err error

		cookie, cookieErr := r.Cookie("session_id")
		if cookieErr == nil && cookie.Value != "" {
			// Try load existing session
			sess, err = m.sessionService.GetSessionByID(r.Context(), cookie.Value)
		}
		if err != nil || sess == nil { // Create new session when missing
			// If we already have a cookie value, reuse it as ID, else let service generate
			newSession := &entities.Session{ID: ""}
			if cookieErr == nil && cookie.Value != "" {
				newSession.ID = cookie.Value
			}
			m.sessionService.CreateSession(r.Context(), newSession) // ignore error fallback handled by service
			sess = newSession
			// Always (re)set cookie to be safe
			http.SetCookie(w, &http.Cookie{
				Name:     "session_id",
				Value:    sess.ID,
				Path:     "/",
				MaxAge:   7 * 24 * 3600, // 1 week
				HttpOnly: true,
				Secure:   os.Getenv("APP_INSECURE") == "", // default secure unless APP_INSECURE is set
				SameSite: http.SameSiteLaxMode,
			})
		}

		// Put session into context
		ctx := context.WithValue(r.Context(), sessionContextKey, sess)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetSessionFromContext retrieves the session stored by middleware.
func GetSessionFromContext(ctx context.Context) (*entities.Session, bool) {
	v := ctx.Value(sessionContextKey)
	if v == nil {
		return nil, false
	}
	s, ok := v.(*entities.Session)
	return s, ok
}

func (m *SessionMiddleware) generateSessionID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
