package rest

import (
	"net/http"

	playerData "github.com/densestvoid/the-amazing-race-score-tracker/data/player"
	playerServices "github.com/densestvoid/the-amazing-race-score-tracker/services/player"
	"github.com/go-chi/chi/v5"
)

type PlayersEndpoints struct {
	sessionMiddleware func(next http.Handler) http.Handler
	playerMiddleware  func(next http.Handler) http.Handler
	playerManager     *playerServices.Manager
}

func NewPlayerEndpoints(sessionMiddleware func(next http.Handler) http.Handler, playerMiddleware func(next http.Handler) http.Handler, playerManager *playerServices.Manager) *PlayersEndpoints {
	return &PlayersEndpoints{
		sessionMiddleware: sessionMiddleware,
		playerMiddleware:  playerMiddleware,
		playerManager:     playerManager,
	}
}

func (e *PlayersEndpoints) NewMux() func(chi.Router) {
	return func(r chi.Router) {
		r.Use(e.sessionMiddleware)

		r.Route("/{player-id}", func(r chi.Router) {
			r.Use(e.playerMiddleware)

			r.Patch("/name", e.PatchPlayerNameEndpoint)
		})
	}
}

func (e *PlayersEndpoints) PatchPlayerNameEndpoint(w http.ResponseWriter, r *http.Request) {
	player := r.Context().Value(PlayerCtxKey{}).(playerData.Player)

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	name := r.PostFormValue("name")

	if err := e.playerManager.UpdatePlayerName(r.Context(), player.ID, name); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
