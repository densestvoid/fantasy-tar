package rest

import (
	"fmt"
	"net/http"
	"strconv"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/player"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/season"
	userData "github.com/densestvoid/the-amazing-race-score-tracker/data/user"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/user"
)

var (
	seasonsListTemplate = tar.InitTemplate("seasons/seasons-list.html")

	seasonsTemplate           = InitSessionTemplate("seasons/seasons.html")
	seasonsCreateFormTemplate = tar.InitTemplate("seasons/components/season-create-form.html")

	seasonInitTemplate   = InitSeasonTemplate("seasons/init.html")
	seasonPlayerTemplate = InitSeasonTemplate("seasons/player.html")
	seasonAdminTemplate  = InitSeasonTemplate("seasons/admin.html")
	baseTemplate         = InitSeasonTemplate("seasons/base.html")

	// Components
	leaderboardComponentTemplate    = tar.InitTemplate("seasons/components/leaderboard.html")
	legRankingsComponentTemplates   = tar.InitTemplate("seasons/components/leg-rankings.html")
	teamRankingsComponentTemplates  = tar.InitTemplate("seasons/components/team-rankings.html")
	scoringComponentTemplate        = tar.InitTemplate("seasons/components/scoring.html")
	resultsComponentTemplate        = tar.InitTemplate("seasons/components/results.html")
	legTeamRankingsByPlayerTemplate = tar.InitTemplate("seasons/components/leg-team-rankings-by-player.html")
	adminLegsComponentsTemplate     = tar.InitTemplate("seasons/components/admin-legs.html")
	adminTeamsComponentsTemplate    = tar.InitTemplate("seasons/components/admin-teams.html")
)

type SeasonEndpoints struct {
	seasonRepo  season.Repository
	userManager *user.Manager
	playerRepo  player.Repository
}

func NewSeasonEndpoints(seasonRepo season.Repository, userManager *user.Manager, playerRepo player.Repository) *SeasonEndpoints {
	return &SeasonEndpoints{
		seasonRepo:  seasonRepo,
		userManager: userManager,
		playerRepo:  playerRepo,
	}
}

func (e *SeasonEndpoints) GetSeasonsEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)

	if err := seasonsTemplate.Execute(w, map[string]interface{}{"Session": s}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonCreateFormEndpoint(w http.ResponseWriter, r *http.Request) {
	if err := seasonsCreateFormTemplate.Execute(w, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) PostSeasonsCreateEndpoint(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	number, err := strconv.ParseInt(r.PostFormValue("season-number"), 10, 8)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	player := season.Season{Number: int(number)}
	if _, err := e.seasonRepo.Create(r.Context(), player); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("HX-Trigger", "season-update")
}

func (e *SeasonEndpoints) GetSeasonsListEndpoint(w http.ResponseWriter, r *http.Request) {
	seasonLists, err := e.seasonRepo.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := seasonsListTemplate.Execute(w, struct {
		Seasons []season.Season
	}{
		Seasons: seasonLists,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	if ok, err := e.seasonRepo.PlayerSeasonInitialized(r.Context(), seas.ID, s.PlayerID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else if ok {
		e.GetSeasonBaseEndpoint(w, r)
		return
	}

	if err := seasonInitTemplate.Execute(w, map[string]interface{}{
		"Session": s,
		"Season":  seas,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonBaseEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	legToPredict, err := e.seasonRepo.GetNextPredictionLeg(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	legToReveal, err := e.seasonRepo.GetNextRevealLeg(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	viewOnly, err := e.seasonRepo.SeasonViewOnly(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Println(legToReveal)

	if err := baseTemplate.Execute(w, map[string]interface{}{
		"Session":      s,
		"Season":       seas,
		"LegToPredict": legToPredict,
		"LegToReveal":  legToReveal,
		"ViewOnly":     viewOnly,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonLeaderboardComponentEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	legs, err := e.seasonRepo.ListLegs(r.Context(), seas.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	seasonPlayers, err := e.seasonRepo.GetPlayersWithPlayerPerspective(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := leaderboardComponentTemplate.Execute(w, map[string]interface{}{
		"Season":  seas,
		"Legs":    legs,
		"Players": seasonPlayers,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonLegRankingsComponentEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	legs, err := e.seasonRepo.ListRankedLegs(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := legRankingsComponentTemplates.Execute(w, map[string]interface{}{
		"Legs": legs,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonTeamRankingsComponentEndpoint(w http.ResponseWriter, r *http.Request) {
	if err := teamRankingsComponentTemplates.Execute(w, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonPlacementsComponentEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	player := r.Context().Value(PlayerCtxKey{}).(player.Player)

	legs, err := e.seasonRepo.ListLegs(r.Context(), seas.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	teams, err := e.seasonRepo.GetSeasonTeams(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rankings, err := e.seasonRepo.GetPlayerRankingsWithPerspective(r.Context(), seas.ID, player.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	placements, err := e.seasonRepo.GetPlacementsWithPerspective(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	scores, err := e.seasonRepo.GetPlayerScoresWithPerspective(r.Context(), seas.ID, player.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := scoringComponentTemplate.Execute(w, map[string]interface{}{
		"Season":     seas,
		"Legs":       legs,
		"Teams":      teams,
		"Rankings":   rankings,
		"Placements": placements,
		"Scores":     scores,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonResultsComponentEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	legs, err := e.seasonRepo.ListLegs(r.Context(), seas.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	teams, err := e.seasonRepo.ListTeamsWithPlacementAverage(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	placements, err := e.seasonRepo.GetPlacementsWithPerspective(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := resultsComponentTemplate.Execute(w, map[string]interface{}{
		"Season":     seas,
		"Legs":       legs,
		"Teams":      teams,
		"Placements": placements,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonLegTeamRankingsByPlayerComponentsEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	leg := r.Context().Value(LegCtxKey{}).(season.Leg)

	teams, err := e.seasonRepo.ListTeamsForLeg(r.Context(), seas.ID, leg.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	players, err := e.playerRepo.ListPlayingPlayers(r.Context(), seas.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rankings, err := e.seasonRepo.GetSeasonLegTeamRankingsByPlayer(r.Context(), seas.ID, leg.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := legTeamRankingsByPlayerTemplate.Execute(w, map[string]interface{}{
		"Teams":    teams,
		"Players":  players,
		"Rankings": rankings,
		"Leg":      leg,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonPlayerEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	player := r.Context().Value(PlayerCtxKey{}).(player.Player)

	legToPredict, err := e.seasonRepo.GetNextPredictionLeg(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	legToReveal, err := e.seasonRepo.GetNextRevealLeg(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := seasonPlayerTemplate.Execute(w, map[string]interface{}{
		"Season":       seas,
		"Player":       player,
		"LegToPredict": legToPredict,
		"LegToReveal":  legToReveal,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonAdminEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	if permitted, err := e.userManager.IsUserPermitted(r.Context(), s.UserID, userData.PermissionManageSeasons); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else if !permitted {
		http.Error(w, "You lack the permissions to manage users.", http.StatusUnauthorized)
		return
	}

	if err := seasonAdminTemplate.Execute(w, map[string]interface{}{
		"Session": s,
		"Season":  seas,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonAdminLegComponentEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	legs, err := e.seasonRepo.ListLegs(r.Context(), seas.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if permitted, err := e.userManager.IsUserPermitted(r.Context(), s.UserID, userData.PermissionManageSeasons); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else if !permitted {
		http.Error(w, "You lack the permissions to manage users.", http.StatusUnauthorized)
		return
	}

	if err := adminLegsComponentsTemplate.Execute(w, map[string]interface{}{
		"Session": s,
		"Season":  seas,
		"Legs":    legs,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) GetSeasonAdminTeamComponentEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	if permitted, err := e.userManager.IsUserPermitted(r.Context(), s.UserID, userData.PermissionManageSeasons); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else if !permitted {
		http.Error(w, "You lack the permissions to manage users.", http.StatusUnauthorized)
		return
	}

	teams, err := e.seasonRepo.ListTeams(r.Context(), seas.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := adminTeamsComponentsTemplate.Execute(w, map[string]interface{}{
		"Session": s,
		"Season":  seas,
		"Teams":   teams,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *SeasonEndpoints) PostPlayerSeasonPlayEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	if err := e.seasonRepo.CreatePlayerSeason(r.Context(), seas.ID, s.PlayerID, false); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("HX-Refresh", "true")
	w.WriteHeader(http.StatusOK)
}

func (e *SeasonEndpoints) PostPlayerSeasonViewEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	if err := e.seasonRepo.CreatePlayerSeason(r.Context(), seas.ID, s.PlayerID, true); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("HX-Refresh", "true")
	w.WriteHeader(http.StatusOK)
}
