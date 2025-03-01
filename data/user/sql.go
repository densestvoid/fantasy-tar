package user

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
)

type SQLRepository struct {
	db *sql.DB
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db}
}

func (r *SQLRepository) CreateUser(ctx context.Context, email, hashedPassword string) (uuid.UUID, error) {
	row := r.db.QueryRowContext(ctx, "INSERT INTO users (id, email, password) VALUES (uuid_generate_v4(), LOWER($1), $2) RETURNING id", email, hashedPassword)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	return id, row.Scan(&id)
}

func (r *SQLRepository) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM users WHERE id = $1", userID)
	return err
}

func (r *SQLRepository) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT users.id AS user_id, LOWER(users.email) AS email, roles.id AS role_id, COALESCE(roles.name, '') AS role_name
		FROM users
			LEFT JOIN user_roles ON user_roles.user_id = users.id
			LEFT JOIN roles ON roles.id = user_roles.role_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		var role Role
		if err := rows.Scan(&user.ID, &user.Email, &role.ID, &role.Name); err != nil {
			return nil, err
		}
		user.Role = &role
		users = append(users, user)
	}
	return users, nil
}

func (r *SQLRepository) GetUserByID(ctx context.Context, id uuid.UUID) (User, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, LOWER(email) AS email, password FROM users WHERE id = $1", id)
	if err := row.Err(); err != nil {
		return User{}, err
	}

	var user User
	return user, row.Scan(&user.ID, &user.Email, &user.HashedPassword)
}

func (r *SQLRepository) GetUserByEmail(ctx context.Context, email string) (User, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, LOWER(email) AS email, password FROM users WHERE LOWER(email) = LOWER($1)", email)
	if err := row.Err(); err != nil {
		return User{}, err
	}

	var user User
	return user, row.Scan(&user.ID, &user.Email, &user.HashedPassword)
}

func (r *SQLRepository) UpdateUserEmail(ctx context.Context, userID uuid.UUID, email string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE users SET email = LOWER($1) WHERE id = $2", email, userID)
	return err
}

func (r *SQLRepository) UpdateUserPassword(ctx context.Context, userID uuid.UUID, hashedPassword string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE users SET password = $1 WHERE id = $2", hashedPassword, userID)
	return err
}

func (r *SQLRepository) IsUserPermitted(ctx context.Context, userID uuid.UUID, permission Permission) (bool, error) {
	row := r.db.QueryRowContext(ctx, `SELECT EXISTS(
		SELECT
		FROM user_roles
			INNER JOIN roles ON roles.id = user_roles.role_id
			INNER JOIN role_permissions ON role_permissions.role_id = roles.id
		WHERE user_roles.user_id = $1 AND role_permissions.permission = $2
	) as permitted`, userID, permission)
	if err := row.Err(); err != nil {
		return false, err
	}

	var permitted bool
	if err := row.Scan(&permitted); errors.Is(err, sql.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return false, err
	}

	return permitted, nil
}

func (r *SQLRepository) ListRoles(ctx context.Context) ([]Role, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, name FROM roles")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []Role
	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.ID, &role.Name); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, nil
}

func (r *SQLRepository) AddUserRole(ctx context.Context, userID, roleID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO user_roles VALUES ($1, $2)", userID, roleID)
	return err
}

func (r *SQLRepository) DeleteUserRoles(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM user_roles WHERE user_id = $1", userID)
	return err
}
