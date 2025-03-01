package session

import (
	"context"

	"github.com/densestvoid/the-amazing-race-score-tracker/data/session"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/user"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Manager struct {
	sessionRepo session.Repository
	userRepo    user.Repository
}

func NewManager(sessionRepo session.Repository, userRepo user.Repository) *Manager {
	return &Manager{
		sessionRepo: sessionRepo,
		userRepo:    userRepo,
	}
}

func (m *Manager) Authenticate(ctx context.Context, email, password string) (uuid.UUID, error) {
	user, err := m.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return uuid.Nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(password)); err != nil {
		return uuid.Nil, err
	}

	return m.sessionRepo.CreateSession(ctx, user.ID)
}

func (m *Manager) GetSession(ctx context.Context, sessionID uuid.UUID) (session.Session, error) {
	return m.sessionRepo.GetSession(ctx, sessionID)
}

func (m *Manager) DeleteSession(ctx context.Context, sessionID uuid.UUID) error {
	return m.sessionRepo.DeleteSession(ctx, sessionID)
}

func (m *Manager) DeleteSessions(ctx context.Context, userID uuid.UUID) error {
	return m.sessionRepo.DeleteSessions(ctx, userID)
}
