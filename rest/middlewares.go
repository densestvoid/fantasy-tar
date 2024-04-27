package rest

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/densestvoid/the-amazing-race-score-tracker/data/player"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/season"
	sessionData "github.com/densestvoid/the-amazing-race-score-tracker/data/session"
	userData "github.com/densestvoid/the-amazing-race-score-tracker/data/user"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/session"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/user"
)

type Session struct {
	sessionData.Session
	CanManageSeasons bool
	CanManageUsers   bool
}

type SessionCtxKey struct{}

func NewSessionMiddleware(manager *session.Manager, userManager *user.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sessionCookie, err := r.Cookie("SessionID")
			if err != nil {
				http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
				return
			}

			sessionID, err := uuid.Parse(sessionCookie.Value)
			if err != nil {
				http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
				return
			}

			session, err := manager.GetSession(r.Context(), sessionID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			canManageSeasons, err := userManager.IsUserPermitted(r.Context(), session.UserID, userData.PermissionManageSeasons)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			canManageUsers, err := userManager.IsUserPermitted(r.Context(), session.UserID, userData.PermissionManageUsers)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			// Keep cookie alive
			http.SetCookie(w, &http.Cookie{
				Name:     "SessionID",
				Value:    sessionID.String(),
				Path:     "/",
				Expires:  time.Now().Add(time.Hour * 24 * 8), // Session expires in 1 week and 1 day
				SameSite: http.SameSiteLaxMode,
			})

			ctx := context.WithValue(r.Context(), SessionCtxKey{}, Session{
				Session:          session,
				CanManageSeasons: canManageSeasons,
				CanManageUsers:   canManageUsers,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type UserCtxKey struct{}

func NewUserMiddleware(userRepo *user.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, err := uuid.Parse(chi.URLParam(r, "user-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			user, err := userRepo.GetUserByID(r.Context(), userID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			ctx := context.WithValue(r.Context(), UserCtxKey{}, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type SeasonCtxKey struct{}

func NewSeasonMiddleware(seasonRepo season.Repository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			seasonID, err := uuid.Parse(chi.URLParam(r, "season-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			season, err := seasonRepo.GetSeason(r.Context(), seasonID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			ctx := context.WithValue(r.Context(), SeasonCtxKey{}, season)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type PlayerCtxKey struct{}

func NewPlayerMiddleware(playerRepo player.Repository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			playerID, err := uuid.Parse(chi.URLParam(r, "player-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			player, err := playerRepo.GetPlayer(r.Context(), playerID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			ctx := context.WithValue(r.Context(), PlayerCtxKey{}, player)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type LegCtxKey struct{}

func NewLegMiddleware(seasonRepo season.Repository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			legID, err := uuid.Parse(chi.URLParam(r, "leg-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			leg, err := seasonRepo.GetLeg(r.Context(), legID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			ctx := context.WithValue(r.Context(), LegCtxKey{}, leg)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type TeamCtxKey struct{}

func NewTeamMiddleware(seasonRepo season.Repository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			teamID, err := uuid.Parse(chi.URLParam(r, "team-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			team, err := seasonRepo.GetTeam(r.Context(), teamID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			ctx := context.WithValue(r.Context(), TeamCtxKey{}, team)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
