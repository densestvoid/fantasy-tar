package player

import (
	"context"

	"github.com/google/uuid"

	"github.com/densestvoid/the-amazing-race-score-tracker/data/player"
)

type Manager struct {
	repo player.Repository
}

func NewManager(repo player.Repository) *Manager {
	return &Manager{
		repo: repo,
	}
}

func (m *Manager) GetPlayerWithUserID(ctx context.Context, userID uuid.UUID) (player.Player, error) {
	return m.repo.GetPlayerWithUserID(ctx, userID)
}

func (m *Manager) UpdatePlayerName(ctx context.Context, playerID uuid.UUID, newName string) error {
	return m.repo.UpdatePlayerName(ctx, playerID, newName)
}

func (m *Manager) DeletePlayer(ctx context.Context, userID uuid.UUID) error {
	return m.repo.DeletePlayer(ctx, userID)
}
