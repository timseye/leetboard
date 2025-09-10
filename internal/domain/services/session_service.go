package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/ports"
)

type SessionService struct {
	sessionRepo    ports.SessionRepository
	avatarProvider ports.AvatarProvider
}

func NewSessionService(repo ports.SessionRepository, avatarProvider ports.AvatarProvider) *SessionService {
	return &SessionService{
		sessionRepo:    repo,
		avatarProvider: avatarProvider,
	}
}

func (s *SessionService) CreateSession(ctx context.Context, session *entities.Session) error {
	session.CreatedAt = time.Now()
	if session.ID == "" {
		session.ID = s.generateSessionID()
	}
	// Assign avatar and name from avatar provider
	char, err := s.avatarProvider.GetRandomCharacter(ctx)
	if err != nil {
		// Fallback if API fails
		session.AvatarURL = ""
		session.UserName = "Anonymous"
	} else {
		session.AvatarURL = char.Image
		session.UserName = char.Name
	}
	return s.sessionRepo.Create(ctx, session)
}

func (s *SessionService) GetSessionByID(ctx context.Context, id string) (*entities.Session, error) {
	return s.sessionRepo.GetByID(ctx, id)
}

func (s *SessionService) DeleteSession(ctx context.Context, id string) error {
	return s.sessionRepo.Delete(ctx, id)
}

func (s *SessionService) UpdateSession(ctx context.Context, session *entities.Session) error {
	return s.sessionRepo.Update(ctx, session)
}

// GetOrCreate loads a session by id, or creates a new one if not found / id empty.
func (s *SessionService) GetOrCreate(ctx context.Context, id string) (*entities.Session, error) {
	if id != "" {
		existing, err := s.sessionRepo.GetByID(ctx, id)
		if err == nil && existing != nil {
			return existing, nil
		}
	}
	ses := &entities.Session{ID: id}
	if err := s.CreateSession(ctx, ses); err != nil {
		return nil, err
	}
	return ses, nil
}

func (s *SessionService) generateSessionID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// AvatarRandomPreview returns a random character without persisting a session.
// Useful for client previews when a session isn't yet established.
func (s *SessionService) AvatarRandomPreview(ctx context.Context) (*ports.Character, error) {
	return s.avatarProvider.GetRandomCharacter(ctx)
}
