package rest

import (
	"net/http"

	"github.com/densestvoid/the-amazing-race-score-tracker/data/session"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/player"
	"github.com/go-chi/chi/v5"
)

var (
// userTemplate = InitTemplate("user.html")
)

type PlayersEndpoints struct {
	sessionMiddleware func(next http.Handler) http.Handler
	playerManager     *player.Manager
}

func NewPlayerEndpoints(sessionMiddleware func(next http.Handler) http.Handler, playerManager *player.Manager) *PlayersEndpoints {
	return &PlayersEndpoints{
		sessionMiddleware: sessionMiddleware,
		playerManager:     playerManager,
	}
}

func (e *PlayersEndpoints) NewMux() func(chi.Router) {
	return func(r chi.Router) {
		r.Use(e.sessionMiddleware)

		r.Patch("/name", e.PatchPlayerNameEndpoint)
	}
}

func (e *PlayersEndpoints) PatchPlayerNameEndpoint(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionCtxKey{}).(session.Session)

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	name := r.PostFormValue("name")

	if err := e.playerManager.UpdatePlayerName(r.Context(), session.PlayerID, name); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
