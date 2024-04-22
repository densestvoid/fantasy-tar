package user

import (
	"context"
	"database/sql"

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

func (r *SQLRepository) GetUserByID(ctx context.Context, id uuid.UUID) (User, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, LOWER(email) as email, password FROM users WHERE id = $1", id)
	if err := row.Err(); err != nil {
		return User{}, err
	}

	var user User
	return user, row.Scan(&user.ID, &user.Email, &user.HashedPassword)
}

func (r *SQLRepository) GetUserByEmail(ctx context.Context, email string) (User, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, LOWER(email) as email, password FROM users WHERE LOWER(email) = LOWER($1)", email)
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
