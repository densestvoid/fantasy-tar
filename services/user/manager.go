package user

import (
	"context"

	"github.com/densestvoid/the-amazing-race-score-tracker/data/player"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/user"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const HashingCost = 10

type EmailValidator interface {
	ValidateEmail(email string) error
}

type PasswordValidator interface {
	ValidatePassword(password string) error
}

type Manager struct {
	userRepo          user.Repository
	playerRepo        player.Repository
	emailValidator    EmailValidator
	passwordValidator PasswordValidator
}

func NewManager(userRepo user.Repository, playerRepo player.Repository, emailValidator EmailValidator, passwordValidator PasswordValidator) *Manager {
	return &Manager{
		userRepo:          userRepo,
		playerRepo:        playerRepo,
		emailValidator:    emailValidator,
		passwordValidator: passwordValidator,
	}
}

func (m *Manager) CreateUser(ctx context.Context, name, email, password string) (uuid.UUID, error) {
	if err := m.emailValidator.ValidateEmail(email); err != nil {
		return uuid.Nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), HashingCost)
	if err != nil {
		return uuid.Nil, err
	}

	userID, err := m.userRepo.CreateUser(ctx, email, string(hashedPassword))
	if err != nil {
		return uuid.Nil, err
	}

	if _, err := m.playerRepo.CreatePlayer(ctx, userID, name); err != nil {
		return uuid.Nil, err
	}

	return userID, nil
}

func (m *Manager) ListUsers(ctx context.Context) ([]user.User, error) {
	return m.userRepo.ListUsers(ctx)
}

func (m *Manager) ListRoles(ctx context.Context) ([]user.Role, error) {
	return m.userRepo.ListRoles(ctx)
}

func (m *Manager) GetUserByID(ctx context.Context, userID uuid.UUID) (user.User, error) {
	return m.userRepo.GetUserByID(ctx, userID)
}

func (m *Manager) UpdateUserEmail(ctx context.Context, userID uuid.UUID, email string) error {
	if err := m.emailValidator.ValidateEmail(email); err != nil {
		return err
	}

	return m.userRepo.UpdateUserEmail(ctx, userID, email)
}

func (m *Manager) UpdateUserPassword(ctx context.Context, activeUserID, userID uuid.UUID, currentPasswowrd, newPassword string) error {
	if err := m.passwordValidator.ValidatePassword(newPassword); err != nil {
		return err
	}

	canManageUsers, err := m.userRepo.IsUserPermitted(ctx, activeUserID, user.PermissionManageUsers)
	if err != nil {
		return err
	}

	if !canManageUsers {
		// If the active user is not a user admin, verify the old password
		user, err := m.userRepo.GetUserByID(ctx, userID)
		if err != nil {
			return err
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(currentPasswowrd)); err != nil {
			return err
		}
	}

	newPasswordHashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), HashingCost)
	if err != nil {
		return err
	}

	return m.userRepo.UpdateUserPassword(ctx, userID, string(newPasswordHashed))
}

func (m *Manager) IsUserPermitted(ctx context.Context, userID uuid.UUID, permission user.Permission) (bool, error) {
	return m.userRepo.IsUserPermitted(ctx, userID, permission)
}

func (m *Manager) SetUserRole(ctx context.Context, userID, roleID uuid.UUID) error {
	if err := m.userRepo.DeleteUserRoles(ctx, userID); err != nil {
		return err
	}

	if roleID == uuid.Nil {
		return nil
	}

	return m.userRepo.AddUserRole(ctx, userID, roleID)
}

func (m *Manager) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	if err := m.userRepo.DeleteUserRoles(ctx, userID); err != nil {
		return err
	}

	return m.userRepo.DeleteUser(ctx, userID)
}
