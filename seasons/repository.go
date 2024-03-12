package seasons

import (
	"context"
	"database/sql"
	"errors"

	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	"github.com/google/uuid"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db}
}

func (r *Repository) Create(ctx context.Context, season Season) (uuid.UUID, error) {
	row := r.db.QueryRowContext(ctx, "INSERT INTO seasons (id, number) VALUES (uuid_generate_v4(), $1) RETURNING id", season.Number)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	return id, row.Scan(&id)
}

func (r *Repository) GetWithPlayerPerspective(ctx context.Context, seasonID, perspectivePlayerID uuid.UUID) (PerspectiveSeason, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, number, view_only
		FROM seasons
			LEFT JOIN player_seasons ON player_seasons.season_id = seasons.id AND player_seasons.player_id = $2
		WHERE seasons.id = $1
		LIMIT 1
	`, seasonID, perspectivePlayerID)
	if err := row.Err(); err != nil {
		return PerspectiveSeason{}, err
	}

	var season PerspectiveSeason
	var viewOnly sql.NullBool
	if err := row.Scan(&season.ID, &season.Number, &viewOnly); err != nil || !viewOnly.Valid {
		return season, err
	}

	season.ViewOnly = viewOnly.Bool

	teams, err := r.GetSeasonTeams(ctx, seasonID, perspectivePlayerID)
	if err != nil {
		return PerspectiveSeason{}, err
	}
	season.Teams = teams

	legRows, err := r.db.QueryContext(ctx, `
		SELECT legs.id, legs.number, legs.locale, legs.finalized, COALESCE(player_legs.revealed, false), COALESCE(player_legs.finalized, false) AS rankings_finalized
		FROM legs
			LEFT JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = $2
		WHERE season_id = $1
		ORDER BY number
	`, seasonID, perspectivePlayerID)
	if err != nil {
		return PerspectiveSeason{}, err
	}
	defer legRows.Close()

	for legRows.Next() {
		leg := PerspectiveLeg{
			Placements: map[uuid.UUID]TablePlacement{},
			Rankings:   map[uuid.UUID]Rank{},
		}
		if err := legRows.Scan(&leg.ID, &leg.Number, &leg.Locale, &leg.Finalized, &leg.Revealed, &leg.RankingsFinalized); err != nil {
			return PerspectiveSeason{}, err
		}

		rows, err := r.db.QueryContext(ctx, `
			SELECT teams.id, placements.id, placements.place, (leg_teams.count-place+1) AS weighted_place, placements.winner, placements.eliminated, rankings.id, rankings.rank
			FROM teams
				LEFT JOIN rankings ON rankings.team_id = teams.id
				LEFT JOIN player_legs ON player_legs.id = rankings.player_leg_id AND player_legs.leg_id = $1 AND player_legs.player_id = $2
				LEFT JOIN placements ON placements.team_id = teams.id
				LEFT JOIN (
					SELECT legs.id AS id, COUNT(placements.id) AS count, legs.number AS number
					FROM legs
						INNER JOIN placements ON placements.leg_id = legs.id
					GROUP BY legs.id
				) AS leg_teams ON leg_teams.id = placements.leg_id
			WHERE placements.leg_id = $1
		`, leg.ID, perspectivePlayerID)
		if err != nil {
			return PerspectiveSeason{}, err
		}
		defer rows.Close()

		for rows.Next() {
			var teamID uuid.UUID
			var placement TablePlacement
			var rank Rank
			if err := rows.Scan(&teamID, &placement.ID, &placement.Place, &placement.WeightedPlace, &placement.Winner, &placement.Eliminated, &rank.ID, &rank.Rank); err != nil {
				return PerspectiveSeason{}, err
			}

			leg.Placements[teamID] = placement
			leg.Rankings[teamID] = rank
		}

		season.Legs = append(season.Legs, leg)
	}

	return season, nil
}

func (r *Repository) List(ctx context.Context) ([]Season, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, number FROM seasons ORDER BY number DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var seasons []Season
	for rows.Next() {
		var season Season
		if err := rows.Scan(&season.ID, &season.Number); err != nil {
			return nil, err
		}
		seasons = append(seasons, season)
	}

	return seasons, nil
}

func (r *Repository) Update(ctx context.Context, season Season) error {
	_, err := r.db.ExecContext(ctx, "UPDATE seasons SET number = $1 WHERE id = $2", season.Number, season.ID)
	return err
}

func (r *Repository) CreateTeam(ctx context.Context, seasonID uuid.UUID, team Team) (uuid.UUID, error) {
	row := r.db.QueryRowContext(ctx, "INSERT INTO teams (id, season_id, partner_a, partner_b) VALUES (uuid_generate_v4(), $1, $2, $3) RETURNING id", seasonID, team.PartnerA, team.PartnerB)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	return id, row.Scan(&id)
}

func (r *Repository) GetTeam(ctx context.Context, id uuid.UUID) (Team, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, season_id, partner_a, partner_b FROM teams WHERE id = $1 LIMIT 1", id)
	if err := row.Err(); err != nil {
		return Team{}, err
	}

	var team Team
	return team, row.Scan(&team.ID, &team.SeasonID, &team.PartnerA, &team.PartnerB)
}

func (r *Repository) GetSeasonTeams(ctx context.Context, seasonID, perspectivePlayerID uuid.UUID) ([]TableTeam, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			teams.id,
			teams.season_id,
			teams.partner_a,
			teams.partner_b,
			COALESCE(AVG(placements.place), 0) AS place_avg,
			COALESCE(SUM(legs.count-place+1), 0) AS score_total
		FROM teams
			INNER JOIN placements ON placements.team_id = teams.id
			INNER JOIN (
				SELECT legs.*, COUNT(placements.id) AS count
				FROM legs
					INNER JOIN placements ON placements.leg_id = legs.id
					INNER JOIN seasons ON seasons.id = legs.season_id
					INNER JOIN player_seasons ON player_seasons.season_id = seasons.id
					INNER JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = player_seasons.player_id
				WHERE seasons.id = $1 AND player_seasons.player_id = $2 AND player_legs.revealed
				GROUP BY legs.id
			) AS legs ON legs.id = placements.leg_id
		WHERE teams.season_id = $1
		GROUP BY teams.id
		ORDER BY BOOL_OR(placements.winner) DESC, score_total DESC, place_avg ASC
	`, seasonID, perspectivePlayerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []TableTeam
	for rows.Next() {
		var team TableTeam
		if err := rows.Scan(&team.ID, &team.SeasonID, &team.PartnerA, &team.PartnerB, &team.PlaceAverage, &team.ScoreTotal); err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}

	return teams, nil
}

func (r *Repository) ListTeams(ctx context.Context, seasonID uuid.UUID) ([]Team, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, partner_a, partner_b FROM teams WHERE season_id = $1", seasonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []Team
	for rows.Next() {
		var team Team
		if err := rows.Scan(&team.ID, &team.PartnerA, &team.PartnerB); err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}

	return teams, nil
}

func (r *Repository) UpdateTeam(ctx context.Context, team Team) error {
	_, err := r.db.ExecContext(ctx, "UPDATE teams SET partner_a = $1, partner_b = $2 WHERE id = $3", team.PartnerA, team.PartnerB, team.ID)
	return err
}

func (r *Repository) CreateLeg(ctx context.Context, seasonID uuid.UUID, leg Leg) (uuid.UUID, error) {
	row := r.db.QueryRowContext(
		ctx,
		"INSERT INTO legs (id, season_id, number, locale, finalized) SELECT uuid_generate_v4(), $1, COUNT(legs)+1, $2, false FROM legs WHERE season_id = $1 RETURNING id",
		seasonID,
		leg.Locale,
	)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	return id, row.Scan(&id)
}

func (r *Repository) GetLeg(ctx context.Context, id uuid.UUID) (Leg, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, season_id, number, locale, finalized FROM legs WHERE id = $1 LIMIT 1", id)
	if err := row.Err(); err != nil {
		return Leg{}, err
	}

	var leg Leg
	return leg, row.Scan(&leg.ID, &leg.SeasonID, &leg.Number, &leg.Locale, &leg.Finalized)
}

func (r *Repository) ListLegs(ctx context.Context, seasonID uuid.UUID) ([]Leg, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, number, locale FROM legs WHERE season_id = $1 ORDER BY number", seasonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var legs []Leg
	for rows.Next() {
		var leg Leg
		if err := rows.Scan(&leg.ID, &leg.Number, &leg.Locale); err != nil {
			return nil, err
		}
		legs = append(legs, leg)
	}

	return legs, nil
}

func (r *Repository) ListUnrankedLegTeams(ctx context.Context, leg Leg, playerID uuid.UUID) ([]Team, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, partner_a, partner_b
		FROM teams
		WHERE season_id = $1 AND id NOT IN (
			SELECT team_id
			FROM placements
				INNER JOIN legs ON legs.id = placements.leg_id
			WHERE legs.number < $2 AND placements.eliminated
		) AND id NOT IN (
			SELECT teams.id
			FROM teams
				INNER JOIN rankings on rankings.team_id = teams.id
				INNER JOIN player_legs on player_legs.id = rankings.player_leg_id
			WHERE player_legs.leg_id = $3 AND player_legs.player_id = $4
		)
	`, leg.SeasonID, leg.Number, leg.ID, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []Team
	for rows.Next() {
		var team Team
		if err := rows.Scan(&team.ID, &team.PartnerA, &team.PartnerB); err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}

	return teams, nil
}

type RankedTeam struct {
	Team
	RankID uuid.UUID
	Rank   int
}

func (r *Repository) ListRankedLegTeams(ctx context.Context, leg Leg, playerID uuid.UUID) ([]RankedTeam, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT teams.id, partner_a, partner_b, rankings.id, rankings.rank
		FROM teams
			INNER JOIN rankings on rankings.team_id = teams.id
			INNER JOIN player_legs on player_legs.id = rankings.player_leg_id AND player_legs.leg_id = $3
		WHERE season_id = $1 AND player_legs.player_id = $4 AND teams.id NOT IN (
			SELECT team_id
			FROM placements
				INNER JOIN legs ON legs.id = placements.leg_id
			WHERE legs.number < $2 AND placements.eliminated
		)
		ORDER BY rank ASC
	`, leg.SeasonID, leg.Number, leg.ID, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []RankedTeam
	for rows.Next() {
		var team RankedTeam
		if err := rows.Scan(&team.ID, &team.PartnerA, &team.PartnerB, &team.RankID, &team.Rank); err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}

	return teams, nil
}

func (r *Repository) DeleteRank(ctx context.Context, rankID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM rankings WHERE id = $1", rankID)
	return err
}

func (r *Repository) ListLegTeamsNotPlaced(ctx context.Context, leg Leg) ([]Team, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, partner_a, partner_b FROM teams WHERE season_id = $1 AND id NOT IN (SELECT team_id FROM placements WHERE leg_id = $2 OR eliminated)", leg.SeasonID, leg.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []Team
	for rows.Next() {
		var team Team
		if err := rows.Scan(&team.ID, &team.PartnerA, &team.PartnerB); err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}

	return teams, nil
}

func (r *Repository) UpdateLeg(ctx context.Context, leg Leg) error {
	_, err := r.db.ExecContext(ctx, "UPDATE legs SET number = $1, locale = $2 WHERE id = $3", leg.Number, leg.Locale, leg.ID)
	return err
}

func (r *Repository) CreatePlacement(ctx context.Context, leg Leg, team Team, placement Placement) (uuid.UUID, error) {
	row := r.db.QueryRowContext(
		ctx,
		"INSERT INTO placements (id, leg_id, team_id, place, winner, eliminated) VALUES (uuid_generate_v4(), $1, $2, $3, $4, $5) RETURNING id",
		leg.ID,
		team.ID,
		placement.Place,
		placement.Winner,
		placement.Eliminated,
	)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	return id, row.Scan(&id)
}

func (r *Repository) GetPlacement(ctx context.Context, id uuid.UUID) (Placement, error) {
	row := r.db.QueryRowContext(ctx, "SELECT place FROM placements WHERE id = $1 LIMIT 1", id)
	if err := row.Err(); err != nil {
		return Placement{}, err
	}

	var placement Placement
	return placement, row.Scan(&placement.Place)
}

func (r *Repository) ListPlacements(ctx context.Context, leg Leg) ([]ListedPlacement, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT placements.id, partner_a, partner_b, place, eliminated FROM placements INNER JOIN teams ON teams.id = placements.team_id WHERE leg_id = $1 ORDER BY place", leg.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var placements []ListedPlacement
	for rows.Next() {
		var placement ListedPlacement
		if err := rows.Scan(&placement.ID, &placement.Team.PartnerA, &placement.Team.PartnerB, &placement.Place, &placement.Eliminated); err != nil {
			return nil, err
		}
		placements = append(placements, placement)
	}

	return placements, nil
}

func (r *Repository) UpdatePlacement(ctx context.Context, placement Placement) error {
	_, err := r.db.ExecContext(ctx, "UPDATE placements SET place = $1 WHERE id = $2", placement.Place, placement.ID)
	return err
}

func (r *Repository) CreatePlayerLeg(ctx context.Context, playerID, legID uuid.UUID) (uuid.UUID, error) {
	row := r.db.QueryRowContext(
		ctx,
		"INSERT INTO player_legs (id, player_id, leg_id, revealed, finalized) VALUES (uuid_generate_v4(), $1, $2, false, false) RETURNING id",
		playerID,
		legID,
	)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	return id, row.Scan(&id)
}

func (r *Repository) CreateRanking(ctx context.Context, playerLegID uuid.UUID, teamID uuid.UUID, rank int) (uuid.UUID, error) {
	row := r.db.QueryRowContext(
		ctx,
		"INSERT INTO rankings (id, player_leg_id, team_id, rank) VALUES (uuid_generate_v4(), $1, $2, $3) RETURNING id",
		playerLegID,
		teamID,
		rank,
	)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	return id, row.Scan(&id)
}

type Rank struct {
	ID          uuid.UUID
	playerLegID uuid.UUID
	TeamID      uuid.UUID
	Rank        int
}

type PlayerLeg struct {
	ID         uuid.UUID
	PlayerID   uuid.UUID
	PlayerName string
	LegID      uuid.UUID
	Finalized  bool
	Revealed   bool
	Ranks      []Rank
}

type PlayerSeason struct {
	PlayerLegs []PlayerLeg
	Teams      []PlayerTeam
}

type PlayerTeam struct {
	Team
	RankAverage float64
	ScoreTotal  float64
	Ranks       []int
	Scores      []float64
}

func (r *Repository) GetPlayerLeg(ctx context.Context, playerID, legID uuid.UUID) (PlayerLeg, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, player_id, leg_id, revealed, finalized FROM player_legs WHERE player_id = $1 AND leg_id = $2", playerID, legID)
	if err := row.Err(); err != nil {
		return PlayerLeg{}, err
	}

	var playerLeg PlayerLeg
	if err := row.Scan(&playerLeg.ID, &playerLeg.PlayerID, &playerLeg.LegID, &playerLeg.Revealed, &playerLeg.Finalized); err != nil {
		return PlayerLeg{}, err
	}

	rows, err := r.db.QueryContext(ctx, "SELECT id, player_leg_id, team_id, rank FROM rankings WHERE player_leg_id = $1 ORDER BY rank", playerLeg.ID)
	if err != nil {
		return PlayerLeg{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var rank Rank
		if err := rows.Scan(&rank.ID, &rank.playerLegID, &rank.TeamID, &rank.Rank); err != nil {
			return PlayerLeg{}, err
		}
		playerLeg.Ranks = append(playerLeg.Ranks, rank)
	}

	return playerLeg, nil
}

func (r *Repository) GetPlayerSeason(ctx context.Context, seasonID, playerID, perspectivePlayerID uuid.UUID) (PlayerSeason, error) {
	var season PlayerSeason

	legRows, err := r.db.QueryContext(ctx, "SELECT id FROM legs WHERE season_id = $1 ORDER BY number", seasonID)
	if err != nil {
		return PlayerSeason{}, err
	}
	defer legRows.Close()

	var legs int
	for legRows.Next() {
		legs += 1
		var legID uuid.UUID
		if err := legRows.Scan(&legID); err != nil {
			return PlayerSeason{}, err
		}
		playerLeg, err := r.GetPlayerLeg(ctx, playerID, legID)
		if err != nil {
			continue
		}
		if playerLeg.Finalized {
			season.PlayerLegs = append(season.PlayerLegs, playerLeg)
		}
	}

	teamRows, err := r.db.QueryContext(ctx, `
		SELECT
			teams.id, partner_a, partner_b,
			COALESCE(
				AVG(
					CASE WHEN legs.revealed
						THEN rankings.rank
						ELSE NULL
					END
				), 0
			) AS rank_avg,
			COALESCE(
				SUM(
					CASE WHEN legs.revealed
						THEN CAST(100/leg_teams.count AS FLOAT) *
							(CASE WHEN rank > place
								THEN place - rank
								ELSE leg_teams.count + (rank-place)
							END)/leg_teams.count
						ELSE 0
					END
				),
			0) AS score_total
		FROM teams
			INNER JOIN rankings ON rankings.team_id = teams.id 
			INNER JOIN player_legs ON player_legs.id = rankings.player_leg_id AND player_legs.player_id = $1
			LEFT JOIN (
				SELECT legs.*, player_legs.revealed AS revealed
				FROM legs
					INNER JOIN seasons ON seasons.id = legs.season_id
					INNER JOIN player_seasons ON player_seasons.season_id = seasons.id
					INNER JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = player_seasons.player_id
				WHERE seasons.id = $2 AND player_seasons.player_id = $3
			) AS legs ON legs.id = player_legs.leg_id
			INNER JOIN placements ON placements.leg_id = player_legs.leg_id AND placements.team_id = teams.id
			INNER JOIN (
				SELECT legs.id AS id, COUNT(placements.id) AS count
				FROM legs
					INNER JOIN placements ON placements.leg_id = legs.id
				GROUP BY legs.id
			) AS leg_teams ON leg_teams.id = placements.leg_id
		WHERE teams.season_id = $2
		GROUP BY teams.id
		ORDER BY BOOL_OR(placements.winner) DESC, score_total DESC, rank_avg ASC
	`, playerID, seasonID, perspectivePlayerID)
	if err != nil {
		return PlayerSeason{}, err
	}
	defer teamRows.Close()

	for teamRows.Next() {
		var team PlayerTeam
		if err := teamRows.Scan(&team.ID, &team.PartnerA, &team.PartnerB, &team.RankAverage, &team.ScoreTotal); err != nil {
			return PlayerSeason{}, err
		}

		rankRows, err := r.db.QueryContext(ctx, `
			SELECT 
				COALESCE(rankings.rank, 0),
				CASE WHEN legs.revealed
					THEN CAST(100/leg_teams.teams AS FLOAT) *
						(CASE WHEN rank > place
							THEN place - rank
							ELSE leg_teams.teams + (rank-place)
						END)/leg_teams.teams
					ELSE 0
				END AS score
			FROM (
				SELECT legs.*, player_legs.revealed AS revealed
				FROM legs
					INNER JOIN seasons ON seasons.id = legs.season_id
					INNER JOIN player_seasons ON player_seasons.season_id = seasons.id
					INNER JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = player_seasons.player_id
				WHERE seasons.id = $4 AND player_seasons.player_id = $3
			) AS legs
				INNER JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = $2
				INNER JOIN rankings ON rankings.player_leg_id = player_legs.id AND rankings.team_id = $1
				LEFT JOIN placements ON placements.leg_id = legs.id AND placements.team_id = $1
				LEFT JOIN (
					SELECT legs.id AS id, COUNT(placements.id) AS teams, legs.number AS number
					FROM legs
						INNER JOIN placements ON placements.leg_id = legs.id
					GROUP BY legs.id
				) AS leg_teams ON leg_teams.id = legs.id
			ORDER BY legs.number ASC
		`, team.ID, playerID, perspectivePlayerID, seasonID)
		if err != nil {
			return PlayerSeason{}, err
		}
		defer rankRows.Close()

		for rankRows.Next() {
			var rank int
			var score float64
			if err := rankRows.Scan(&rank, &score); err != nil {
				return PlayerSeason{}, err
			}

			team.Ranks = append(team.Ranks, rank)
			team.Scores = append(team.Scores, score)
		}

		season.Teams = append(season.Teams, team)
	}

	return season, nil
}

func (r *Repository) UpdatePlayerLeg(ctx context.Context, playerLeg PlayerLeg) error {
	_, err := r.db.ExecContext(ctx, "UPDATE player_legs SET revealed = $1, finalized = $2 WHERE id = $3", playerLeg.Revealed, playerLeg.Finalized, playerLeg.ID)
	return err
}

func (r *Repository) GetPlayersWithPlayerPerspective(ctx context.Context, seasonID, perspectivePlayerID uuid.UUID) ([]SeasonPlayer, error) {
	playerRows, err := r.db.QueryContext(ctx, `
		SELECT players.id, players.name, SUM(COALESCE(player_legs.score, 0)) AS total
		FROM players
			LEFT JOIN player_seasons ON player_seasons.player_id = players.id AND player_seasons.season_id = $1
			LEFT JOIN (
				SELECT
					player_legs.player_id AS player_id,
					SUM(
						COALESCE(
							CAST(100/placement_count.count AS FLOAT) * (CASE WHEN rankings.rank > placements.place
								THEN placements.place - rankings.rank
								ELSE placement_count.count + (rankings.rank-placements.place)
							END)/placement_count.count,
							0
						)
					) AS score
				FROM (
					SELECT legs.*, player_legs.revealed AS revealed
					FROM legs
						INNER JOIN seasons ON seasons.id = legs.season_id
						INNER JOIN player_seasons ON player_seasons.season_id = seasons.id
						INNER JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = player_seasons.player_id
					WHERE seasons.id = $1 AND player_seasons.player_id = $2
				) AS legs
					LEFT JOIN placements ON placements.leg_id = legs.id
					LEFT JOIN (
						SELECT leg_id, COUNT(*) as count
						FROM placements
						GROUP BY leg_id
					) AS placement_count ON placement_count.leg_id = legs.id
					LEFT JOIN player_legs ON player_legs.leg_id = legs.id
					LEFT JOIN rankings ON rankings.player_leg_id = player_legs.id AND rankings.team_id = placements.team_id
				WHERE legs.season_id = $1 AND legs.revealed = true
				GROUP BY player_legs.player_id, legs.id
			) AS player_legs ON player_legs.player_id = players.id
		WHERE player_seasons.view_only = false
		GROUP BY players.id
		ORDER BY total DESC, players.name ASC
	`, seasonID, perspectivePlayerID)
	if err != nil {
		return nil, err
	}
	defer playerRows.Close()

	var players []SeasonPlayer
	for playerRows.Next() {
		var player SeasonPlayer
		if err := playerRows.Scan(&player.PlayerID, &player.PlayerName, &player.Total); err != nil {
			return nil, err
		}

		legRows, err := r.db.QueryContext(ctx, `
			SELECT
				legs.id,
				legs.number,
				SUM(
					COALESCE(
						CAST(100/placement_count.count AS FLOAT) * (CASE WHEN rankings.rank > placements.place
							THEN placements.place - rankings.rank
							ELSE placement_count.count + (rankings.rank-placements.place)
						END)/placement_count.count,
						0
					)
				) AS score
			FROM (
				SELECT legs.*, player_legs.revealed AS revealed
				FROM legs
					INNER JOIN seasons ON seasons.id = legs.season_id
					INNER JOIN player_seasons ON player_seasons.season_id = seasons.id
					INNER JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = player_seasons.player_id
				WHERE seasons.id = $1 AND player_seasons.player_id = $3
			) AS legs
				LEFT JOIN placements ON placements.leg_id = legs.id
				LEFT JOIN (
					SELECT leg_id, COUNT(*) as count
					FROM placements
					GROUP BY leg_id
				) AS placement_count ON placement_count.leg_id = legs.id
				LEFT JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = $2
				LEFT JOIN rankings ON rankings.player_leg_id = player_legs.id AND rankings.team_id = placements.team_id
			WHERE legs.season_id = $1 AND legs.revealed
			GROUP BY player_legs.player_id, legs.id, legs.number
			ORDER BY legs.number
		`, seasonID, player.PlayerID, perspectivePlayerID)
		if err != nil {
			return nil, err
		}
		defer legRows.Close()

		for legRows.Next() {
			var leg SeasonPlayerLeg
			if err := legRows.Scan(&leg.LegID, &leg.LegNumber, &leg.Score); err != nil {
				return nil, err
			}

			player.Legs = append(player.Legs, leg)
		}

		players = append(players, player)
	}

	return players, nil
}

type TeamRankings struct {
	Team
	RankAvg     float64
	LegRankAvgs []float64
}

func (r *Repository) GetSeasonTeamRankings(ctx context.Context, seasonID, perspectivePlayerID uuid.UUID) ([]TeamRankings, error) {
	teamRows, err := r.db.QueryContext(ctx, `
		SELECT teams.*, COALESCE(AVG(CASE WHEN legs.revealed THEN rankings.rank ELSE NULL END), 0) as rank_avg
		FROM teams
			INNER JOIN rankings ON rankings.team_id = teams.id
			INNER JOIN player_legs ON player_legs.id = rankings.player_leg_id
			LEFT JOIN (
				SELECT legs.*, player_legs.revealed AS revealed
				FROM legs
					INNER JOIN seasons ON seasons.id = legs.season_id
					INNER JOIN player_seasons ON player_seasons.season_id = seasons.id
					INNER JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = player_seasons.player_id
				WHERE seasons.id = $1 AND player_seasons.player_id = $2
			) AS legs ON legs.id = player_legs.leg_id
		WHERE teams.season_id = $1
		GROUP BY teams.id
		ORDER BY rank_avg ASC
	`, seasonID, perspectivePlayerID)
	if err != nil {
		return nil, err
	}
	defer teamRows.Close()

	var teams []TeamRankings
	for teamRows.Next() {
		var team TeamRankings
		if err := teamRows.Scan(&team.ID, &team.SeasonID, &team.PartnerA, &team.PartnerB, &team.RankAvg); err != nil {
			return nil, err
		}

		legRows, err := r.db.QueryContext(ctx, `
			SELECT COALESCE(AVG(rankings.rank), 0) as rank_avg
			FROM legs
				LEFT JOIN (
					SELECT DISTINCT(leg_id), revealed
					FROM player_legs
					WHERE player_id = $2
				) AS perspective_player_legs ON perspective_player_legs.leg_id = legs.id
				LEFT JOIN player_legs ON player_legs.leg_id = perspective_player_legs.leg_id OR ((
					SELECT view_only
					FROM player_seasons
					WHERE season_id = $3 AND player_id = $2
				) AND player_legs.leg_id = legs.id)
				LEFT JOIN rankings ON rankings.player_leg_id = player_legs.id AND rankings.team_id = $1
			WHERE legs.season_id = $3
			GROUP BY legs.id
			ORDER BY legs.number ASC
		`, team.ID, perspectivePlayerID, seasonID)
		if err != nil {
			return nil, err
		}
		defer legRows.Close()

		for legRows.Next() {
			var legRankAvg float64
			if err := legRows.Scan(&legRankAvg); err != nil {
				return nil, err
			}

			team.LegRankAvgs = append(team.LegRankAvgs, legRankAvg)
		}

		teams = append(teams, team)
	}

	return teams, nil
}

type PlayerTeamRankings struct {
	users.Player
	TeamRankAvgs map[uuid.UUID]float64
}

func (r *Repository) GetSeasonTeamRankingsByPlayer(ctx context.Context, seasonID, perspectivePlayerID uuid.UUID) ([]PlayerTeamRankings, error) {
	playerRows, err := r.db.QueryContext(ctx, `
		SELECT players.id, players.name
		FROM rankings
			INNER JOIN player_legs ON player_legs.id = rankings.player_leg_id
			LEFT JOIN (
				SELECT legs.*, player_legs.revealed AS revealed
				FROM legs
					INNER JOIN seasons ON seasons.id = legs.season_id
					INNER JOIN player_seasons ON player_seasons.season_id = seasons.id
					INNER JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = player_seasons.player_id
				WHERE seasons.id = $1 AND player_seasons.player_id = $2
			) AS legs ON legs.id = player_legs.leg_id
			INNER JOIN teams ON teams.id = rankings.team_id
			LEFT JOIN placements ON placements.leg_id = player_legs.leg_id AND placements.team_id = teams.id
			LEFT JOIN (
				SELECT legs.id AS id, COUNT(placements.id) AS count
				FROM legs
					INNER JOIN placements ON placements.leg_id = legs.id
				GROUP BY legs.id
			) AS leg_teams ON leg_teams.id = placements.leg_id
			INNER JOIN players ON players.id = player_legs.player_id
		WHERE teams.season_id = $1
		GROUP BY players.id
		ORDER BY COALESCE(SUM(CASE WHEN legs.revealed THEN (leg_teams.count-place+1)*(leg_teams.count-rankings.rank+1) ELSE NULL END), 0)
	`, seasonID, perspectivePlayerID)
	if err != nil {
		return nil, err
	}
	defer playerRows.Close()

	var playerRankings []PlayerTeamRankings
	for playerRows.Next() {
		var playerRanking = PlayerTeamRankings{TeamRankAvgs: map[uuid.UUID]float64{}}
		if err := playerRows.Scan(&playerRanking.ID, &playerRanking.Name); err != nil {
			return nil, err
		}

		teamRankRows, err := r.db.QueryContext(ctx, `
			SELECT teams.id, COALESCE(AVG(rankings.rank), 0) as rank_avg
			FROM rankings
				INNER JOIN teams ON teams.id = rankings.team_id
				INNER JOIN player_legs ON player_legs.id = rankings.player_leg_id
				INNER JOIN (
					SELECT legs.*, player_legs.revealed AS revealed
					FROM legs
						INNER JOIN seasons ON seasons.id = legs.season_id
						INNER JOIN player_seasons ON player_seasons.season_id = seasons.id
						INNER JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = player_seasons.player_id
					WHERE seasons.id = $3 AND player_seasons.player_id = $2
				) AS legs ON legs.id = player_legs.leg_id
			WHERE player_legs.player_id = $1
			GROUP BY teams.id
		`, playerRanking.ID, perspectivePlayerID, seasonID)
		if err != nil {
			return nil, err
		}
		defer teamRankRows.Close()

		for teamRankRows.Next() {
			var teamID uuid.UUID
			var rankAvg float64
			if err := teamRankRows.Scan(&teamID, &rankAvg); err != nil {
				return nil, err
			}

			playerRanking.TeamRankAvgs[teamID] = rankAvg
		}

		playerRankings = append(playerRankings, playerRanking)
	}

	return playerRankings, nil
}

func (r *Repository) PlayerSeasonInitialized(ctx context.Context, seasonID, playerID uuid.UUID) (bool, error) {
	row := r.db.QueryRowContext(ctx, "SELECT FROM player_seasons WHERE season_id = $1 AND player_id = $2", seasonID, playerID)
	if err := row.Err(); err != nil {
		return false, err
	}

	if errors.Is(row.Scan(), sql.ErrNoRows) {
		return false, nil
	}

	return true, nil
}

func (r *Repository) SeasonViewOnly(ctx context.Context, seasonID, playerID uuid.UUID) (bool, error) {
	row := r.db.QueryRowContext(ctx, "SELECT view_only FROM player_seasons WHERE season_id = $1 AND player_id = $2", seasonID, playerID)
	if err := row.Err(); err != nil {
		return false, err
	}

	var viewOnly bool
	if errors.Is(row.Scan(&viewOnly), sql.ErrNoRows) {
		return false, nil
	}

	return viewOnly, nil
}

func (r *Repository) GetNextPlayerLeg(ctx context.Context, seasonID, playerID uuid.UUID) (*Leg, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT legs.id, legs.finalized
		FROM legs
			LEFT JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = $2
			LEFT JOIN player_seasons ON player_seasons.player_id = player_legs.player_id
		WHERE legs.season_id = $1 AND ((player_legs.id IS NULL AND player_seasons.view_only) OR (NOT player_legs.revealed))
		ORDER BY legs.number ASC
		LIMIT 1
	`, seasonID, playerID)
	if err := row.Err(); err != nil {
		return nil, err
	}

	var leg Leg
	if err := row.Scan(&leg.ID, &leg.Finalized); err != nil {
		return nil, nil
	}

	return &leg, nil
}

func (r *Repository) CreatePlayerSeason(ctx context.Context, seasonID, playerID uuid.UUID, viewOnly bool) error {
	row := r.db.QueryRowContext(
		ctx,
		"INSERT INTO player_seasons (season_id, player_id, view_only) VALUES ($1, $2, $3)",
		seasonID,
		playerID,
		viewOnly,
	)

	return row.Err()
}

func (r *Repository) FinalizeLeg(ctx context.Context, legID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, "UPDATE legs SET finalized = true WHERE id = $1", legID)
	return err
}

func (r *Repository) GetTeamsForLeg(ctx context.Context, seasonID, legID uuid.UUID) ([]Team, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT teams.id, teams.partner_a, teams.partner_b
		FROM teams
		WHERE teams.season_id = $1 AND id NOT IN (
			SELECT team_id
			FROM placements
				INNER JOIN legs ON legs.id = placements.leg_id
			WHERE placements.eliminated AND legs.number < (
				SELECT number
				FROM legs
				WHERE id = $2
				LIMIT 1
			) 
		)
	`, seasonID, legID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []Team
	for rows.Next() {
		var team Team
		if err := rows.Scan(&team.ID, &team.PartnerA, &team.PartnerB); err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}

	return teams, nil
}

type PlayerLegRanks struct {
	users.Player
	Ranks map[uuid.UUID]Rank
}

func (r *Repository) GetTeamRankingsByLegPerPLayer(ctx context.Context, seasonID, legID uuid.UUID) ([]PlayerLegRanks, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT players.id, players.name
		FROM players
			INNER JOIN player_legs ON player_legs.player_id = players.id
		WHERE player_legs.leg_id = $1
	`, legID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []PlayerLegRanks
	for rows.Next() {
		player := PlayerLegRanks{Ranks: make(map[uuid.UUID]Rank)}
		if err := rows.Scan(&player.ID, &player.Name); err != nil {
			return nil, err
		}

		rankRows, err := r.db.QueryContext(ctx, `
			SELECT rankings.id, rankings.team_id, rankings.rank
			FROM rankings
				INNER JOIN player_legs ON player_legs.id = rankings.player_leg_id
				INNER JOIN teams ON teams.id = rankings.team_id
			WHERE player_legs.leg_id = $1 AND player_legs.player_id = $2
		`, legID, player.ID)
		if err != nil {
			return nil, err
		}
		defer rankRows.Close()

		for rankRows.Next() {
			var rank Rank
			if err := rankRows.Scan(&rank.ID, &rank.TeamID, &rank.Rank); err != nil {
				return nil, err
			}
			player.Ranks[rank.TeamID] = rank
		}

		players = append(players, player)
	}

	return players, nil
}

func (r *Repository) GetLegFinalized(ctx context.Context, seasonID, legID, playerID uuid.UUID) (bool, error) {
	row := r.db.QueryRowContext(ctx, "SELECT player_legs.finalized FROM player_legs INNER JOIN legs ON legs.id = player_legs.leg_id WHERE legs.season_id = $1 AND legs.id = $2 AND player_legs.player_id = $3", seasonID, legID, playerID)
	if err := row.Err(); err != nil {
		return false, err
	}

	var revealed bool
	if errors.Is(row.Scan(&revealed), sql.ErrNoRows) {
		return false, nil
	}

	return revealed, nil
}
