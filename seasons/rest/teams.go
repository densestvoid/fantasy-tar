package rest

import (
	"fmt"
	"net/http"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/seasons"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

var (
	teamTemplate  = InitTemplate("seasons/team.html")
	teamsTemplate = InitTemplate("seasons/teams.html")
)

type TeamWrapper struct {
	repo     *seasons.Repository
	seasoner *Seasoner
}

func NewTeamWrapper(repo *seasons.Repository, seasoner *Seasoner) *TeamWrapper {
	return &TeamWrapper{
		repo:     repo,
		seasoner: seasoner,
	}
}

type WrappedTeam func(session users.Session, season seasons.PerspectiveSeason, team seasons.Team) http.HandlerFunc

func (s *TeamWrapper) WrapTeam(f WrappedTeam) http.HandlerFunc {
	return s.seasoner.Season(func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			teamID, err := uuid.Parse(chi.URLParam(r, "team-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			team, err := s.repo.GetTeam(r.Context(), teamID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			f(session, season, team)(w, r)
		}
	})
}

func PostTeamsCreate(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			partnerA := r.PostFormValue("partnerA")
			partnerB := r.PostFormValue("partnerB")

			if _, err := repo.CreateTeam(r.Context(), season.ID, seasons.Team{
				PartnerA: partnerA,
				PartnerB: partnerB,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Add("HX-Trigger", "season-update")
			w.WriteHeader(http.StatusOK)
		}
	}
}

func GetTeamsList(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			teams, err := repo.ListTeams(r.Context(), season.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := tar.ListTemplate.Execute(w, tar.List[seasons.Team]{
				Endpoint: fmt.Sprintf("/seasons/%s/teams", season.ID),
				Items:    teams,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}
	}
}

func GetSeasonTeamEndpoint(repo *seasons.Repository) WrappedTeam {
	return func(session users.Session, season seasons.PerspectiveSeason, team seasons.Team) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := teamTemplate.Execute(w, session, season, struct {
				Team seasons.Team
			}{
				Team: team,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func GetSeasonTeamsEndpoint(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			viewOnly, err := repo.SeasonViewOnly(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			teamsRankings, err := repo.GetSeasonTeamRankings(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			playerRankings, err := repo.GetSeasonTeamRankingsByPlayer(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := teamsTemplate.Execute(w, session, season, struct {
				ViewOnly bool
				Teams    []seasons.TeamRankings
				Players  []seasons.PlayerTeamRankings
			}{
				ViewOnly: viewOnly,
				Teams:    teamsRankings,
				Players:  playerRankings,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}
