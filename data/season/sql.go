package season

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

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

func (r *Repository) GetSeason(ctx context.Context, seasonID uuid.UUID) (Season, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, number
		FROM seasons
		WHERE seasons.id = $1
		LIMIT 1
	`, seasonID)
	if err := row.Err(); err != nil {
		return Season{}, err
	}

	var season Season
	if err := row.Scan(&season.ID, &season.Number); err != nil {
		return Season{}, err
	}

	return season, nil
}

// Map with LegID of map with TeamID of Placements
type IntersectionKey[T, U comparable] struct {
	A T
	B U
}

type IntersectionKeyValueMap[T, U comparable, V any] map[IntersectionKey[T, U]]V

func (m IntersectionKeyValueMap[T, U, V]) Exists(a T, b U) bool {
	_, ok := m[IntersectionKey[T, U]{A: a, B: b}]
	return ok
}

func (m IntersectionKeyValueMap[T, U, V]) Get(a T, b U) V {
	return m[IntersectionKey[T, U]{A: a, B: b}]
}

func (r *Repository) GetPlayerRankingsWithPerspective(ctx context.Context, seasonID, playerID, perspectivePlayerID uuid.UUID) (IntersectionKeyValueMap[uuid.UUID, uuid.UUID, int], error) {
	rankingRows, err := r.db.QueryContext(ctx, `
		SELECT
			pl.leg_id,
			r.team_id,
			r.rank
		FROM rankings AS r
			INNER JOIN player_legs AS pl ON pl.id = r.player_leg_id
			INNER JOIN legs ON legs.id = pl.leg_id
			INNER JOIN player_legs AS ppl ON ppl.leg_id = legs.id
		WHERE legs.season_id = $1 AND pl.player_id = $2 AND pl.finalized AND ppl.player_id = $3
	`, seasonID, playerID, perspectivePlayerID)
	if err != nil {
		return nil, err
	}
	defer rankingRows.Close()

	rankings := make(IntersectionKeyValueMap[uuid.UUID, uuid.UUID, int])
	for rankingRows.Next() {
		var (
			legID, teamID uuid.UUID
			rank          int
		)

		if err := rankingRows.Scan(&legID, &teamID, &rank); err != nil {
			return nil, err
		}

		rankings[IntersectionKey[uuid.UUID, uuid.UUID]{
			A: legID,
			B: teamID,
		}] = rank
	}

	return rankings, nil
}

func (r *Repository) GetPlacementsWithPerspective(ctx context.Context, seasonID, perspectivePlayerID uuid.UUID) (IntersectionKeyValueMap[uuid.UUID, uuid.UUID, int], error) {
	placementRows, err := r.db.QueryContext(ctx, `
		SELECT
			p.leg_id,
			p.team_id,
			p.place
		FROM placements AS p
			INNER JOIN legs ON legs.id = p.leg_id
			INNER JOIN player_legs AS pl ON pl.leg_id = p.leg_id
		WHERE legs.season_id = $1 AND pl.player_id = $2 AND pl.revealed
	`, seasonID, perspectivePlayerID)
	if err != nil {
		return nil, err
	}
	defer placementRows.Close()

	placements := make(IntersectionKeyValueMap[uuid.UUID, uuid.UUID, int])
	for placementRows.Next() {
		var (
			legID, teamID uuid.UUID
			place         int
		)

		if err := placementRows.Scan(&legID, &teamID, &place); err != nil {
			return nil, err
		}

		placements[IntersectionKey[uuid.UUID, uuid.UUID]{
			A: legID,
			B: teamID,
		}] = place
	}

	return placements, nil
}

func (r *Repository) GetPlayerScoresWithPerspective(ctx context.Context, seasonID, playerID, perspectivePlayerID uuid.UUID) (IntersectionKeyValueMap[uuid.UUID, uuid.UUID, float64], error) {
	scoreRows, err := r.db.QueryContext(ctx, `
		SELECT
			l.id,
			r.team_id,
			CAST(100 AS FLOAT)/leg_teams.num_teams *
				(CASE WHEN rank > place
					THEN place - rank
					ELSE leg_teams.num_teams + (rank-place)
				END)/leg_teams.num_teams
		FROM legs AS l
			INNER JOIN placements AS p ON p.leg_id = l.id
			INNER JOIN player_legs AS pl ON pl.leg_id = l.id
			INNER JOIN player_legs AS ppl ON ppl.leg_id = l.id
			INNER JOIN rankings AS r ON r.player_leg_id = pl.id AND r.team_id = p.team_id
			INNER JOIN (
				SELECT
					placements.leg_id AS leg_id,
					COUNT(placements.id) AS num_teams
				FROM placements
				GROUP BY placements.leg_id
			) AS leg_teams ON leg_teams.leg_id = l.id
		WHERE l.season_id = $1 AND pl.player_id = $2 AND pl.finalized AND ppl.player_id = $3 AND ppl.revealed
	`, seasonID, playerID, perspectivePlayerID)
	if err != nil {
		return nil, err
	}
	defer scoreRows.Close()

	scores := make(IntersectionKeyValueMap[uuid.UUID, uuid.UUID, float64])
	for scoreRows.Next() {
		var (
			legID, teamID uuid.UUID
			score         float64
		)

		if err := scoreRows.Scan(&legID, &teamID, &score); err != nil {
			return nil, err
		}

		scores[IntersectionKey[uuid.UUID, uuid.UUID]{
			A: legID,
			B: teamID,
		}] = score
	}

	return scores, nil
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

func (r *Repository) CreateTeam(ctx context.Context, seasonID uuid.UUID, team Team) (uuid.UUID, error) {
	row := r.db.QueryRowContext(ctx, "INSERT INTO teams (id, season_id, partner_a, partner_b) VALUES (uuid_generate_v4(), $1, $2, $3) RETURNING id", seasonID, team.PartnerA, team.PartnerB)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	return id, row.Scan(&id)
}

func (r *Repository) UpdateTeam(ctx context.Context, teamID uuid.UUID, partnerA, partnerB string) error {
	_, err := r.db.ExecContext(
		ctx,
		"UPDATE teams SET partner_a = $2, partner_b = $3 WHERE id = $1",
		teamID, partnerA, partnerB,
	)
	return err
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
			COALESCE(AVG(rankings.rank), 0) AS rank_avg,
			COALESCE(AVG(placements.place), 0) AS place_avg,
			COALESCE(SUM(team_leg_scores.score), 0) AS score_total
		FROM teams
			INNER JOIN placements ON placements.team_id = teams.id
			INNER JOIN (
				SELECT pl.leg_id, rankings.team_id, rankings.rank
				FROM rankings
					INNER JOIN player_legs AS pl ON pl.id = rankings.player_leg_id
					INNER JOIN legs ON legs.id = pl.leg_id
				WHERE legs.season_id = $1 AND pl.player_id = $2
			) AS rankings ON rankings.leg_id = placements.leg_id AND rankings.team_id = placements.team_id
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
			INNER JOIN (
				SELECT
					l.id,
					r.team_id,
					CAST(100/leg_teams.num_teams AS FLOAT) *
						(CASE WHEN rank > place
							THEN place - rank
							ELSE leg_teams.num_teams + (rank-place)
						END)/leg_teams.num_teams AS score
				FROM legs AS l
					INNER JOIN placements AS p ON p.leg_id = l.id
					INNER JOIN player_legs AS pl ON pl.leg_id = l.id
					INNER JOIN rankings AS r ON r.player_leg_id = pl.id AND r.team_id = p.team_id
					INNER JOIN (
						SELECT
							placements.leg_id AS leg_id,
							COUNT(placements.id) AS num_teams
						FROM placements
						GROUP BY placements.leg_id
					) AS leg_teams ON leg_teams.leg_id = l.id
				WHERE l.season_id = $1 AND pl.player_id = $2 AND pl.revealed
			) AS team_leg_scores ON team_leg_scores.id = placements.leg_id AND team_leg_scores.team_id = placements.team_id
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
		if err := rows.Scan(&team.ID, &team.SeasonID, &team.PartnerA, &team.PartnerB, &team.RankAverage, &team.PlaceAverage, &team.ScoreTotal); err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}

	return teams, nil
}

func (r *Repository) ListTeamsWithPlacementAverage(ctx context.Context, seasonID, perspectivePlayerID uuid.UUID) ([]TableTeam, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			teams.id,
			teams.season_id,
			teams.partner_a,
			teams.partner_b,
			COALESCE(AVG(placements.place), 0) AS place_avg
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
		ORDER BY BOOL_OR(placements.winner) DESC, place_avg ASC
	`, seasonID, perspectivePlayerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []TableTeam
	for rows.Next() {
		var team TableTeam
		if err := rows.Scan(&team.ID, &team.SeasonID, &team.PartnerA, &team.PartnerB, &team.PlaceAverage); err != nil {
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

func (r *Repository) ListTeamsForLeg(ctx context.Context, seasonID uuid.UUID, legID uuid.UUID) ([]Team, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, partner_a, partner_b
		FROM teams
		WHERE season_id = $1 AND id NOT IN (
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

func (r *Repository) UpdateLeg(ctx context.Context, legID uuid.UUID, locale string) error {
	_, err := r.db.ExecContext(
		ctx,
		"UPDATE legs SET locale = $2 WHERE id = $1",
		legID,
		locale,
	)
	return err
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

func (r *Repository) ListRankedLegs(ctx context.Context, seasonID uuid.UUID, playerID uuid.UUID) ([]Leg, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT legs.id, legs.number, legs.locale
		FROM legs
			INNER JOIN player_seasons ps ON ps.season_id = legs.season_id AND ps.player_id = $2
			LEFT JOIN player_legs pl ON pl.leg_id = legs.id
		WHERE legs.season_id = $1 and ps.player_id = $2 and (pl.finalized or ps.view_only and pl.revealed)
		ORDER BY legs.number`,
		seasonID, playerID,
	)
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

func (r *Repository) ListUnplacedLegTeams(ctx context.Context, leg Leg) ([]Team, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, partner_a, partner_b
		FROM teams
		WHERE season_id = $1 AND id NOT IN (
			SELECT team_id
			FROM placements
				INNER JOIN legs ON legs.id = placements.leg_id
			WHERE (legs.number < $2 AND placements.eliminated) OR legs.id = $3
		)
	`, leg.SeasonID, leg.Number, leg.ID)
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

type PlacedTeam struct {
	Team
	Placement
}

func (r *Repository) ListPlacedLegTeams(ctx context.Context, leg Leg) ([]PlacedTeam, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT teams.id, partner_a, partner_b, placements.id, placements.place, placements.winner, placements.eliminated
		FROM teams
			INNER JOIN placements ON teams.id = placements.team_id
		WHERE season_id = $1 AND placements.leg_id = $2
		ORDER BY place ASC
	`, leg.SeasonID, leg.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []PlacedTeam
	for rows.Next() {
		var team PlacedTeam
		if err := rows.Scan(&team.Team.ID, &team.PartnerA, &team.PartnerB, &team.Placement.ID, &team.Place, &team.Winner, &team.Eliminated); err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}

	return teams, nil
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

func (r *Repository) DeletePlace(ctx context.Context, placeID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM placements WHERE id = $1", placeID)
	return err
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

func (r *Repository) CreatePlacement(ctx context.Context, legID, teamID uuid.UUID, place Placement) (uuid.UUID, error) {
	row := r.db.QueryRowContext(
		ctx,
		"INSERT INTO placements (id, leg_id, team_id, place, winner, eliminated) VALUES (uuid_generate_v4(), $1, $2, $3, $4, $5) RETURNING id",
		legID,
		teamID,
		place.Place,
		place.Winner,
		place.Eliminated,
	)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	return id, row.Scan(&id)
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

func (r *Repository) GetSeasonTeamRankingsByLeg(ctx context.Context, seasonID, perspectivePlayerID uuid.UUID) (IntersectionKeyValueMap[uuid.UUID, uuid.UUID, float64], error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT legs.id, rankings.team_id, AVG(rankings.rank) AS rank
		FROM rankings
			INNER JOIN player_legs AS pl ON pl.id = rankings.player_leg_id
			INNER JOIN legs ON legs.id = pl.leg_id
			INNER JOIN player_legs AS ppl ON ppl.leg_id = legs.id AND ppl.player_id = $2 AND ppl.revealed
		WHERE legs.season_id = $1
		GROUP BY legs.id, rankings.team_id
	`, seasonID, perspectivePlayerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teamRankingsByLeg := make(IntersectionKeyValueMap[uuid.UUID, uuid.UUID, float64])
	for rows.Next() {
		var (
			legID, teamID uuid.UUID
			rankAvg       float64
		)
		if err := rows.Scan(&legID, &teamID, &rankAvg); err != nil {
			return nil, err
		}
		teamRankingsByLeg[IntersectionKey[uuid.UUID, uuid.UUID]{
			A: legID,
			B: teamID,
		}] = rankAvg
	}

	return teamRankingsByLeg, nil
}

func (r *Repository) GetSeasonTeamRankingsByPlayer(ctx context.Context, seasonID, perspectivePlayerID uuid.UUID) (IntersectionKeyValueMap[uuid.UUID, uuid.UUID, float64], error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT pl.player_id, rankings.team_id, AVG(rankings.rank) AS rank
		FROM rankings
			INNER JOIN player_legs AS pl ON pl.id = rankings.player_leg_id
			INNER JOIN legs ON legs.id = pl.leg_id
			INNER JOIN player_legs AS ppl ON ppl.leg_id = legs.id AND ppl.player_id = $2 AND ppl.revealed
		WHERE legs.season_id = $1
		GROUP BY pl.player_id, rankings.team_id
	`, seasonID, perspectivePlayerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teamRankingsByPlayer := make(IntersectionKeyValueMap[uuid.UUID, uuid.UUID, float64])
	for rows.Next() {
		var (
			playerID, teamID uuid.UUID
			rankAvg          float64
		)
		if err := rows.Scan(&playerID, &teamID, &rankAvg); err != nil {
			return nil, err
		}
		teamRankingsByPlayer[IntersectionKey[uuid.UUID, uuid.UUID]{
			A: playerID,
			B: teamID,
		}] = rankAvg
	}

	return teamRankingsByPlayer, nil
}

func (r *Repository) GetSeasonLegTeamRankingsByPlayer(ctx context.Context, seasonID, legID, perspectivePlayerID uuid.UUID) (IntersectionKeyValueMap[uuid.UUID, uuid.UUID, int], error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT pl.player_id, rankings.team_id, rankings.rank AS rank
		FROM rankings
			INNER JOIN player_legs AS pl ON pl.id = rankings.player_leg_id
			INNER JOIN player_seasons AS ps ON ps.player_id = pl.player_id
			INNER JOIN legs ON legs.id = pl.leg_id
			INNER JOIN player_legs AS ppl ON ppl.leg_id = legs.id AND ppl.player_id = $2
		WHERE legs.season_id = $1 AND legs.id = $3 AND NOT ps.view_only
	`, seasonID, perspectivePlayerID, legID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teamRankingsByPlayer := make(IntersectionKeyValueMap[uuid.UUID, uuid.UUID, int])
	for rows.Next() {
		var (
			playerID, teamID uuid.UUID
			rank             int
		)
		if err := rows.Scan(&playerID, &teamID, &rank); err != nil {
			return nil, err
		}
		teamRankingsByPlayer[IntersectionKey[uuid.UUID, uuid.UUID]{
			A: playerID,
			B: teamID,
		}] = rank
	}

	return teamRankingsByPlayer, nil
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

func (r *Repository) GetNextRevealLeg(ctx context.Context, seasonID, playerID uuid.UUID) (uuid.UUID, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT legs.id
		FROM legs
			LEFT JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = $2
			LEFT JOIN player_seasons ON player_seasons.player_id = $2
		WHERE legs.season_id = $1 AND legs.finalized AND ((player_legs.id IS NULL AND player_seasons.view_only) OR (NOT player_legs.revealed))
		ORDER BY legs.number ASC
		LIMIT 1
	`, seasonID, playerID)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var legID uuid.UUID
	if err := row.Scan(&legID); errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, nil
	} else if err != nil {
		return uuid.Nil, err
	}

	fmt.Println(legID)

	return legID, nil
}

func (r *Repository) GetNextPredictionLeg(ctx context.Context, seasonID, playerID uuid.UUID) (uuid.UUID, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT legs.id
		FROM legs
			LEFT JOIN player_legs ON player_legs.leg_id = legs.id AND player_legs.player_id = $2
		WHERE legs.season_id = $1 AND player_legs.id IS NULL OR player_legs.finalized = false
		ORDER BY legs.number ASC
		LIMIT 1
	`, seasonID, playerID)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var legID uuid.UUID
	if err := row.Scan(&legID); errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, nil
	} else if err != nil {
		return uuid.Nil, err
	}

	return legID, nil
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
