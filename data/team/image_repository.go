package team

import (
	"context"

	"github.com/google/uuid"
)

type ImageRepository interface {
	StoreImageID(ctx context.Context, teamID, imageID uuid.UUID) error
	GetImageID(ctx context.Context, teamID uuid.UUID) (uuid.UUID, error)
	DeleteImageID(ctx context.Context, teamID uuid.UUID) error
}
