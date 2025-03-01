package session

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

func (r *SQLRepository) CreateSession(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	row := r.db.QueryRowContext(ctx, "INSERT INTO sessions (id, user_id, admin_enabled) VALUES (uuid_generate_v4(), $1, false) RETURNING id", userID)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var sessionID uuid.UUID
	return sessionID, row.Scan(&sessionID)
}

func (r *SQLRepository) GetSession(ctx context.Context, sessionID uuid.UUID) (Session, error) {
	row := r.db.QueryRowContext(ctx, "SELECT sessions.id, users.id, players.id FROM sessions, users, players WHERE sessions.id = $1 AND sessions.user_id = users.id AND users.id = players.user_id", sessionID)
	if err := row.Err(); err != nil {
		return Session{}, err
	}

	var session Session
	return session, row.Scan(&session.ID, &session.UserID, &session.PlayerID)
}

func (r *SQLRepository) DeleteSession(ctx context.Context, sessionID uuid.UUID) error {
	if _, err := r.db.ExecContext(ctx, "DELETE FROM sessions WHERE id = $1", sessionID); err != nil {
		return err
	}

	return nil
}

func (r *SQLRepository) DeleteSessions(ctx context.Context, userID uuid.UUID) error {
	if _, err := r.db.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = $1", userID); err != nil {
		return err
	}

	return nil
}
