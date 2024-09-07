package rest

import (
	"net/http"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/player"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/season"
	"github.com/google/uuid"
)

var (
	teamTemplate                 = InitSeasonTemplate("seasons/team.html")
	teamsTemplate                = InitSeasonTemplate("seasons/teams.html")
	teamRankingsByLegTemplate    = tar.InitTemplate("seasons/components/team-ranks-by-leg.html")
	teamRankingsByPlayerTemplate = tar.InitTemplate("seasons/components/team-ranks-by-player.html")
	editTeamTemplate             = tar.InitTemplate("seasons/components/edit-team.html")
)

type TeamEndpoints struct {
	playerRepo player.Repository
	seasonRepo season.Repository
}

func (e *TeamEndpoints) PutTeam(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SeasonCtxKey{}).(season.Season)

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	partnerA := r.PostFormValue("partnerA")
	partnerB := r.PostFormValue("partnerB")
	teamID, err := uuid.Parse(r.PostFormValue("id"))
	if err != nil || teamID == uuid.Nil {
		// Leg doesn't exist yet, create it
		if _, err := e.seasonRepo.CreateTeam(r.Context(), s.ID, season.Team{
			PartnerA: partnerA,
			PartnerB: partnerB,
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		if err := e.seasonRepo.UpdateTeam(r.Context(), teamID, partnerA, partnerB); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

	}

	w.Header().Add("HX-Trigger", "team-update")
	w.WriteHeader(http.StatusOK)
}

func (e *TeamEndpoints) GetSeasonTeamEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	team := r.Context().Value(TeamCtxKey{}).(season.Team)

	if err := teamTemplate.Execute(w, map[string]interface{}{
		"Session": s,
		"Season":  seas,
		"Team":    team,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *TeamEndpoints) GetSeasonTeamsEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	if err := teamsTemplate.Execute(w, map[string]interface{}{
		"Session": s,
		"Season":  seas,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *TeamEndpoints) GetSeasonTeamRankingsByLegComponentsEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	teams, err := e.seasonRepo.ListTeams(r.Context(), seas.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	legs, err := e.seasonRepo.ListLegs(r.Context(), seas.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rankings, err := e.seasonRepo.GetSeasonTeamRankingsByLeg(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := teamRankingsByLegTemplate.Execute(w, map[string]interface{}{
		"Teams":    teams,
		"Legs":     legs,
		"Rankings": rankings,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *TeamEndpoints) GetSeasonTeamRankingsByPlayerComponentsEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	teams, err := e.seasonRepo.ListTeams(r.Context(), seas.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	players, err := e.playerRepo.ListPlayingPlayers(r.Context(), seas.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rankings, err := e.seasonRepo.GetSeasonTeamRankingsByPlayer(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := teamRankingsByPlayerTemplate.Execute(w, map[string]interface{}{
		"Teams":    teams,
		"Players":  players,
		"Rankings": rankings,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *TeamEndpoints) GetSeasonEditTeamEndpoint(w http.ResponseWriter, r *http.Request) {
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)

	var team season.Team
	if v := r.Context().Value(TeamCtxKey{}); v != nil {
		team = v.(season.Team)
	}

	if err := editTeamTemplate.Execute(w, map[string]interface{}{
		"Season": seas,
		"Team":   team,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
