package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"1337b04rd/internal/domain/entities"
	"1337b04rd/internal/domain/ports"
	"1337b04rd/internal/infrastructure/adapters"
)

type SessionService struct {
	sessionRepo   ports.SessionRepository
	avatarAdapter *adapters.RickAndMortyAdapter
}

func NewSessionService(repo ports.SessionRepository) *SessionService {
	return &SessionService{
		sessionRepo:   repo,
		avatarAdapter: adapters.NewRickAndMortyAdapter(),
	}
}

func (s *SessionService) CreateSession(ctx context.Context, session *entities.Session) error {
	session.CreatedAt = time.Now()
	if session.ID == "" {
		session.ID = s.generateSessionID()
	}
	// Assign avatar and name from Rick and Morty API
	char, err := s.avatarAdapter.GetRandomCharacter()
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

func (s *SessionService) generateSessionID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
