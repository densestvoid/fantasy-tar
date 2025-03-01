package user

import (
	"context"

	"github.com/google/uuid"
)

type User struct {
	ID             uuid.UUID
	Email          string
	HashedPassword string
	Role           *Role
}

type Role struct {
	ID   uuid.UUID
	Name string
}

type Permission string

const (
	PermissionManageUsers   = "manage_users"
	PermissionManageSeasons = "manage_seasons"
)

type Repository interface {
	CreateUser(ctx context.Context, email, password string) (uuid.UUID, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) error
	ListUsers(ctx context.Context) ([]User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (User, error)
	GetUserByEmail(ctx context.Context, email string) (User, error)
	UpdateUserEmail(ctx context.Context, userID uuid.UUID, newEmail string) error
	UpdateUserPassword(ctx context.Context, userID uuid.UUID, newPassword string) error
	ListRoles(ctx context.Context) ([]Role, error)
	AddUserRole(ctx context.Context, userID, roleID uuid.UUID) error
	DeleteUserRoles(ctx context.Context, userID uuid.UUID) error
	IsUserPermitted(ctx context.Context, userID uuid.UUID, permission Permission) (bool, error)
}
