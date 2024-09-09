package image

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

var ErrDoesNotExist = errors.New("does not exist")

type Repository interface {
	Store(ctx context.Context, teamID uuid.UUID, key string) error
	Get(ctx context.Context, teamID uuid.UUID) (string, error)
	Delete(ctx context.Context, teamID uuid.UUID) error
}
