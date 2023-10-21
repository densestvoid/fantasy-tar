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

type WrappedTeam func(session users.Session, season seasons.Season, team seasons.Team) http.HandlerFunc

func (s *TeamWrapper) WrapTeam(f WrappedTeam) http.HandlerFunc {
	return s.seasoner.Season(func(session users.Session, season seasons.Season) http.HandlerFunc {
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
	return func(session users.Session, season seasons.Season) http.HandlerFunc {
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
	return func(session users.Session, season seasons.Season) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			teams, err := repo.ListTeams(r.Context(), season)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			tar.ListTemplate.Execute(w, tar.List[seasons.Team]{
				Endpoint: fmt.Sprintf("/seasons/%s/teams", season.ID),
				Items:    teams,
			})
		}
	}
}
