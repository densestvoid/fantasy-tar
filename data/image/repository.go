package image

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Store(ctx context.Context, teamID uuid.UUID, key string) error
	Get(ctx context.Context, teamID uuid.UUID) (string, error)
	Delete(ctx context.Context, teamID uuid.UUID) error
}
