package player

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

func (r *SQLRepository) CreatePlayer(ctx context.Context, userID uuid.UUID, name string) (uuid.UUID, error) {
	row := r.db.QueryRowContext(ctx, "INSERT INTO players (id, user_id, name) VALUES (uuid_generate_v4(), $1, $2) RETURNING id", userID, name)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	return id, row.Scan(&id)
}

func (r *SQLRepository) GetPlayer(ctx context.Context, id uuid.UUID) (Player, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, user_id, name FROM players WHERE id = $1 LIMIT 1", id)
	if err := row.Err(); err != nil {
		return Player{}, err
	}

	var player Player
	return player, row.Scan(&player.ID, &player.UserID, &player.Name)
}

func (r *SQLRepository) GetPlayerWithUserID(ctx context.Context, id uuid.UUID) (Player, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, user_id, name FROM players WHERE user_id = $1 LIMIT 1", id)
	if err := row.Err(); err != nil {
		return Player{}, err
	}

	var player Player
	return player, row.Scan(&player.ID, &player.UserID, &player.Name)
}

func (r *SQLRepository) ListPlayers(ctx context.Context) ([]Player, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, name FROM players")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []Player
	for rows.Next() {
		var player Player
		if err := rows.Scan(&player.ID, &player.Name); err != nil {
			return nil, err
		}
		players = append(players, player)
	}

	return players, nil
}

func (r *SQLRepository) ListPlayingPlayers(ctx context.Context, seasonID uuid.UUID) ([]Player, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name
		FROM players
			INNER JOIN player_seasons AS ps ON ps.player_id = players.id
		WHERE ps.season_id = $1 AND NOT ps.view_only
	`, seasonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []Player
	for rows.Next() {
		var player Player
		if err := rows.Scan(&player.ID, &player.Name); err != nil {
			return nil, err
		}
		players = append(players, player)
	}

	return players, nil
}

func (r *SQLRepository) UpdatePlayerName(ctx context.Context, playerID uuid.UUID, newName string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE players SET name = $1 WHERE id = $2", newName, playerID)
	return err
}

func (r *SQLRepository) DeletePlayer(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM players WHERE user_id = $1", userID)
	return err
}
