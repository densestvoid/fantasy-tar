package season

import (
	"context"

	"github.com/densestvoid/the-amazing-race-score-tracker/data/season"
	"github.com/google/uuid"
)

type Manager struct {
	seasonRepo *season.Repository
}

func NewManager(seasonRepo *season.Repository) *Manager {
	return &Manager{
		seasonRepo: seasonRepo,
	}
}

func (m *Manager) DeletePlayer(ctx context.Context, userID uuid.UUID) error {
	if err := m.seasonRepo.DeletePlayerRanks(ctx, userID); err != nil {
		return err
	}

	if err := m.seasonRepo.DeletePlayerLegs(ctx, userID); err != nil {
		return err
	}

	return m.seasonRepo.DeletePlayerSeasons(ctx, userID)
}
