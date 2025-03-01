package deleter

import (
	"context"

	"github.com/google/uuid"

	"github.com/densestvoid/the-amazing-race-score-tracker/services/player"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/season"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/session"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/user"
)

type Deleter struct {
	userManager    *user.Manager
	playerManager  *player.Manager
	sessionManager *session.Manager
	seasonManager  season.Manager
}

func NewDeleter(userManager *user.Manager, playerManager *player.Manager, sessionManager *session.Manager, seasonManager *season.Manager) *Deleter {
	return &Deleter{
		userManager:    userManager,
		playerManager:  playerManager,
		sessionManager: sessionManager,
		seasonManager:  *seasonManager,
	}
}

func (d *Deleter) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	// Delete season data
	if err := d.seasonManager.DeletePlayer(ctx, userID); err != nil {
		return err
	}

	// Delete player
	if err := d.playerManager.DeletePlayer(ctx, userID); err != nil {
		return err
	}

	// Delete session
	if err := d.sessionManager.DeleteSessions(ctx, userID); err != nil {
		return err
	}

	// Delete user
	return d.userManager.DeleteUser(ctx, userID)
}
