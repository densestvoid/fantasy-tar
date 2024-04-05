package user

import (
	"context"

	"github.com/google/uuid"
)

type User struct {
	ID             uuid.UUID
	Email          string
	HashedPassword string
}

type Repository interface {
	CreateUser(ctx context.Context, email, password string) (uuid.UUID, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (User, error)
	GetUserByEmail(ctx context.Context, email string) (User, error)
	UpdateUserEmail(ctx context.Context, userID uuid.UUID, newEmail string) error
	UpdateUserPassword(ctx context.Context, userID uuid.UUID, newPassword string) error
}
