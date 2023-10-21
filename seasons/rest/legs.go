package rest

import (
	"fmt"
	"net/http"
	"strconv"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/seasons"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type LegWrapper struct {
	repo     *seasons.Repository
	seasoner *Seasoner
}

func NewLegWrapper(repo *seasons.Repository, seasoner *Seasoner) *LegWrapper {
	return &LegWrapper{
		repo:     repo,
		seasoner: seasoner,
	}
}

type WrappedLeg func(session users.Session, season seasons.Season, leg seasons.Leg) http.HandlerFunc

func (s *LegWrapper) WrapLeg(f WrappedLeg) http.HandlerFunc {
	return s.seasoner.Season(func(session users.Session, season seasons.Season) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			legID, err := uuid.Parse(chi.URLParam(r, "leg-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			leg, err := s.repo.GetLeg(r.Context(), legID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			f(session, season, leg)(w, r)
		}
	})
}

func PostLegCreate(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.Season) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			locale := r.PostFormValue("locale")

			if _, err := repo.CreateLeg(r.Context(), season, seasons.Leg{
				Locale: locale,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Add("HX-Trigger", "leg-update")
			w.WriteHeader(http.StatusOK)
		}
	}
}

func GetLegList(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.Season) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			legs, err := repo.ListLegs(r.Context(), season.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			tar.ListTemplate.Execute(w, tar.List[seasons.Leg]{
				Endpoint: fmt.Sprintf("/seasons/%s/legs", season.ID),
				Items:    legs,
			})
		}
	}
}

func GetLegPlacementCreate(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.Season, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			teams, err := repo.ListLegTeamsNotPlaced(r.Context(), leg)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := placementFormTemplate.Execute(w, struct {
				Leg   seasons.Leg
				Teams []seasons.Team
			}{
				Leg:   leg,
				Teams: teams,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func PostLegPlacementCreate(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.Season, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			teamID, err := uuid.Parse(r.PostFormValue("team-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			team, err := repo.GetTeam(r.Context(), teamID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			place, err := strconv.ParseInt(r.PostFormValue("place"), 10, 8)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			winner := r.PostFormValue("winner") == "on"
			eliminated := r.PostFormValue("eliminated") == "on"

			if _, err := repo.CreatePlacement(r.Context(), leg, team, seasons.Placement{
				Place:      int(place),
				Winner:     winner,
				Eliminated: eliminated,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Add("HX-Trigger", "leg-update")
			w.WriteHeader(http.StatusOK)
		}
	}
}

func GetLegPlacementList(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.Season, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			placements, err := repo.ListPlacements(r.Context(), leg)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := tar.ListTemplate.Execute(w, tar.List[seasons.ListedPlacement]{
				Endpoint: "placement",
				Items:    placements,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}
