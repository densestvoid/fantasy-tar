package session

import (
	"context"

	"github.com/google/uuid"
)

type Session struct {
	ID, UserID, PlayerID uuid.UUID
}

type Repository interface {
	CreateSession(ctx context.Context, userID uuid.UUID) (uuid.UUID, error)
	GetSession(ctx context.Context, sessionID uuid.UUID) (Session, error)
	DeleteSession(ctx context.Context, sessionID uuid.UUID) error
	DeleteSessions(ctx context.Context, userID uuid.UUID) error
}
