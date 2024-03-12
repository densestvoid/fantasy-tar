package rest

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/seasons"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	usersrest "github.com/densestvoid/the-amazing-race-score-tracker/users/rest"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

var (
	seasonsListTemplate  = tar.InitTemplate("seasons/seasons-list.html")
	seasonsTemplate      = usersrest.InitTemplate("seasons/seasons.html")
	seasonsAdminTemplate = usersrest.InitTemplate("seasons/seasons-admin.html")
	seasonInitTemplate   = InitTemplate("seasons/init.html")
	seasonTemplate       = InitTemplate("seasons/player.html")
	seasonAdminTemplate  = InitTemplate("seasons/admin.html")
)

type Seasoner struct {
	repo       *seasons.Repository
	authorizer *usersrest.Authorizer
}

func NewSeasoner(repo *seasons.Repository, authorizer *usersrest.Authorizer) *Seasoner {
	return &Seasoner{
		repo:       repo,
		authorizer: authorizer,
	}
}

type Seasoned func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc

func (s *Seasoner) Season(f Seasoned) http.HandlerFunc {
	return s.authorizer.Authorize(func(session users.Session) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			seasonID, err := uuid.Parse(chi.URLParam(r, "season-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			season, err := s.repo.GetWithPlayerPerspective(r.Context(), seasonID, session.Player.ID)
			if errors.Is(err, sql.ErrNoRows) {
				f(session, season)(w, r)
				return
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			f(session, season)(w, r)
		}
	})
}

func GetSeasonsEndpoint(repo *seasons.Repository) usersrest.Authorized {
	return func(session users.Session) http.HandlerFunc {
		if session.AdminEnabled {
			return GetSeasonsWithAdminEndpoint(repo, session)
		}

		return GetSeasonsWithoutAdminEndpoint(repo, session)
	}
}

func GetSeasonsWithoutAdminEndpoint(repo *seasons.Repository, session users.Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := seasonsTemplate.Execute(w, session, nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func GetSeasonsWithAdminEndpoint(repo *seasons.Repository, session users.Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := seasonsAdminTemplate.Execute(w, session, nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func PostSeasonsCreateEndpoint(repo *seasons.Repository) usersrest.Authorized {
	return func(session users.Session) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			number, err := strconv.ParseInt(r.PostFormValue("season-number"), 10, 8)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			player := seasons.Season{Number: int(number)}
			if _, err := repo.Create(r.Context(), player); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Add("HX-Trigger", "season-update")
			w.WriteHeader(http.StatusOK)
		}
	}
}

func GetSeasonsListEndpoint(repo *seasons.Repository) usersrest.Authorized {
	return func(session users.Session) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			seasonLists, err := repo.List(r.Context())
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := seasonsListTemplate.Execute(w, struct {
				Seasons []seasons.Season
			}{
				Seasons: seasonLists,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func GetSeasonEndpoint(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if ok, err := repo.PlayerSeasonInitialized(r.Context(), season.ID, session.Player.ID); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			} else if ok {
				http.Redirect(w, r, fmt.Sprintf("/seasons/%s/leaderboard", season.ID), http.StatusSeeOther)
				return
			}

			if err := seasonInitTemplate.Execute(w, session, season, nil); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func GetSeasonLeaderboardEndpoint(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			nextPlayerLeg, err := repo.GetNextPlayerLeg(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			viewOnly, err := repo.SeasonViewOnly(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			seasonPlayers, err := repo.GetPlayersWithPlayerPerspective(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := leaderboardTemplate.Execute(w, session, season, struct {
				NextPlayerLeg *seasons.Leg
				ViewOnly      bool
				Players       []seasons.SeasonPlayer
			}{
				NextPlayerLeg: nextPlayerLeg,
				ViewOnly:      viewOnly,
				Players:       seasonPlayers,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}
