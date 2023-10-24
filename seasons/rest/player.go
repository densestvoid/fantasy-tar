package rest

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/densestvoid/the-amazing-race-score-tracker/seasons"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
)

var (
	seasonViewTemplate  = InitTemplate("seasons/player-view.html")
	leaderboardTemplate = InitTemplate("seasons/leaderboard.html")
)

func GetSeasonPlayerEndpoint(repo *seasons.Repository, userRepo *users.Repository) Seasoned {
	getSeasonPlayerWithAdminEndpoint := GetSeasonPlayerWithAdminEndpoint(repo)
	getSeasonPlayerWithoutAdminEndpoint := GetSeasonPlayerWithoutAdminEndpoint(repo, userRepo)

	return func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		if session.AdminEnabled {
			return getSeasonPlayerWithAdminEndpoint(session, season)
		}

		return getSeasonPlayerWithoutAdminEndpoint(session, season)
	}
}

func GetSeasonPlayerWithoutAdminEndpoint(repo *seasons.Repository, userRepo *users.Repository) Seasoned {
	return func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			season, err := repo.GetWithPlayerPerspective(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			viewOnly, err := repo.SeasonViewOnly(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			playerID, err := uuid.Parse(chi.URLParam(r, "player-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			playerSeason, err := repo.GetPlayerSeason(r.Context(), season.ID, playerID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			player, err := userRepo.GetPlayer(r.Context(), playerID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if playerID == session.Player.ID {
				if err := seasonTemplate.Execute(w, session, season, struct {
					PlayerSeason seasons.PlayerSeason
				}{
					PlayerSeason: playerSeason,
				}); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
			} else {
				if err := seasonViewTemplate.Execute(w, session, season, struct {
					ViewOnly     bool
					Player       users.Player
					PlayerSeason seasons.PlayerSeason
				}{
					ViewOnly:     viewOnly,
					Player:       player,
					PlayerSeason: playerSeason,
				}); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
			}
		}
	}
}

func GetSeasonPlayerWithAdminEndpoint(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			season, err := repo.GetWithPlayerPerspective(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := seasonAdminTemplate.Execute(w, session, season, nil); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func PostPlayerSeasonPlayEndpoint(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := repo.CreatePlayerSeason(r.Context(), season.ID, session.Player.ID, false); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, fmt.Sprintf("/seasons/%s/leaderboard", season.ID), http.StatusSeeOther)
		}
	}
}

func PostPlayerSeasonViewEndpoint(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := repo.CreatePlayerSeason(r.Context(), season.ID, session.Player.ID, true); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, fmt.Sprintf("/seasons/%s/leaderboard", season.ID), http.StatusSeeOther)
		}
	}
}
