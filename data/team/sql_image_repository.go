package team

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type SQLImageRepository struct {
	db *sql.DB
}

func NewSQLRepository(db *sql.DB) *SQLImageRepository {
	return &SQLImageRepository{db: db}
}

func (r *SQLImageRepository) StoreImageID(ctx context.Context, teamID, imageID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO team_images (team_id, image_id) VALUES ($1, $2)`, teamID, imageID)
	return err
}

func (r *SQLImageRepository) GetImageID(ctx context.Context, teamID uuid.UUID) (uuid.UUID, error) {
	row := r.db.QueryRowContext(ctx, `SELECT image_id FROM team_images WHERE team_id = $1`, teamID)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var imageID uuid.UUID
	if err := row.Scan(&imageID); err != nil {
		return uuid.Nil, err
	}

	return imageID, nil
}

func (r *SQLImageRepository) DeleteImageID(ctx context.Context, teamID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM team_images WHERE team_id = $1`, teamID)
	return err
}
