package users

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
)

const HashingCost = 10

type User struct {
	ID             uuid.UUID
	Email          string
	HashedPassword string
}

type Player struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Name   string
}

type Session struct {
	ID           uuid.UUID
	User         User
	Player       Player
	AdminEnabled bool
}

func (p Player) String() string {
	return p.Name
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db}
}

func (r *Repository) CreatePlayer(ctx context.Context, player Player) (uuid.UUID, error) {
	row := r.db.QueryRowContext(ctx, "INSERT INTO players (id, user_id, name) VALUES (uuid_generate_v4(), $1, $2) RETURNING id", player.UserID, player.Name)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	return id, row.Scan(&id)
}

func (r *Repository) GetPlayer(ctx context.Context, id uuid.UUID) (Player, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, user_id, name FROM players WHERE id = $1 LIMIT 1", id)
	if err := row.Err(); err != nil {
		return Player{}, err
	}

	var player Player
	return player, row.Scan(&player.ID, &player.UserID, &player.Name)
}

func (r *Repository) ListPlayers(ctx context.Context) ([]Player, error) {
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

func (r *Repository) UpdatePlayer(ctx context.Context, player Player) error {
	_, err := r.db.ExecContext(ctx, "UPDATE players SET name = $1 WHERE id = $2", player.Name, player.ID)
	return err
}

func (r *Repository) CreateUser(ctx context.Context, user User) (uuid.UUID, error) {
	row := r.db.QueryRowContext(ctx, "INSERT INTO users (id, email, password) VALUES (uuid_generate_v4(), $1, $2) RETURNING id", user.Email, user.HashedPassword)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	return id, row.Scan(&id)
}

func (r *Repository) GetUserByID(ctx context.Context, id uuid.UUID) (User, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, email, password FROM users WHERE id = $1", id)
	if err := row.Err(); err != nil {
		return User{}, err
	}

	var user User
	return user, row.Scan(&user.ID, &user.Email, &user.HashedPassword)
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (User, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, email, password FROM users WHERE email = $1", email)
	if err := row.Err(); err != nil {
		return User{}, err
	}

	var user User
	return user, row.Scan(&user.ID, &user.Email, &user.HashedPassword)
}

func (r *Repository) UpdateUser(ctx context.Context, user User) error {
	_, err := r.db.ExecContext(ctx, "UPDATE users SET email = $1, password = $2 WHERE id = $3", user.Email, user.HashedPassword, user.ID)
	return err
}

func (r *Repository) CreateSession(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	row := r.db.QueryRowContext(ctx, "INSERT INTO sessions (id, user_id, admin_enabled) VALUES (uuid_generate_v4(), $1, false) RETURNING id", userID)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var sessionID uuid.UUID
	return sessionID, row.Scan(&sessionID)
}

func (r *Repository) GetSession(ctx context.Context, sessionID uuid.UUID) (Session, error) {
	row := r.db.QueryRowContext(ctx, "SELECT sessions.id, users.id, users.email, players.id, players.name, sessions.admin_enabled FROM sessions, users, players WHERE sessions.id = $1 AND sessions.user_id = users.id AND users.id = players.user_id", sessionID)
	if err := row.Err(); err != nil {
		return Session{}, err
	}

	var session Session
	return session, row.Scan(&session.ID, &session.User.ID, &session.User.Email, &session.Player.ID, &session.Player.Name, &session.AdminEnabled)
}

func (r *Repository) UpdateSession(ctx context.Context, session Session) error {
	_, err := r.db.ExecContext(ctx, "UPDATE sessions SET admin_enabled = $1 WHERE id = $2", session.AdminEnabled, session.ID)
	return err
}

func (r *Repository) DeleteSession(ctx context.Context, sessionID uuid.UUID) error {
	if _, err := r.db.ExecContext(ctx, "DELETE FROM sessions WHERE id = $1", sessionID); err != nil {
		return err
	}

	return nil
}
