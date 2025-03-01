package player

import (
	"context"

	"github.com/google/uuid"
)

type Player struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Name   string
}

type Repository interface {
	CreatePlayer(ctx context.Context, userID uuid.UUID, name string) (uuid.UUID, error)
	GetPlayer(ctx context.Context, playerID uuid.UUID) (Player, error)
	GetPlayerWithUserID(ctx context.Context, userID uuid.UUID) (Player, error)
	ListPlayers(ctx context.Context) ([]Player, error)
	ListPlayingPlayers(ctx context.Context, seasonID uuid.UUID) ([]Player, error)
	UpdatePlayerName(ctx context.Context, playerID uuid.UUID, newName string) error
	DeletePlayer(ctx context.Context, playerID uuid.UUID) error
}
