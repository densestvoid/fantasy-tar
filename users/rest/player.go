package users

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/densestvoid/the-amazing-race-score-tracker/users"
)

func NewPlayerMux(repo *users.Repository, authorizer *Authorizer) func(chi.Router) {
	return func(r chi.Router) {
		r.Patch("/name", authorizer.Authorize(PatchPlayerNameEndpoint(repo)))
	}
}

func PatchPlayerNameEndpoint(repo *users.Repository) Authorized {
	return func(session users.Session) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			player, err := repo.GetPlayer(r.Context(), session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			player.Name = r.PostFormValue("name")

			if err := repo.UpdatePlayer(r.Context(), player); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusOK)
		}
	}
}
