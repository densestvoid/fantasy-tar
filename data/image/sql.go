package image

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

func (r *SQLRepository) Store(ctx context.Context, teamID uuid.UUID, key string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO team_images (id, team_id, filepath)
		VALUES (uuid_generate_v4(), $1, $2)
	`, teamID, key)
	return err
}

func (r *SQLRepository) Get(ctx context.Context, teamID uuid.UUID) (string, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT filepath
		FROM team_images
		WHERE team_id = $1
	`, teamID)
	if err := row.Err(); err != nil {
		return "", err
	}

	var key string
	if err := row.Scan(&key); err != nil {
		return "nil", err
	}

	return key, nil
}

func (r *SQLRepository) Delete(ctx context.Context, teamID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE
		FROM team_images
		WHERE team_id = $1
	`, teamID)
	return err
}
