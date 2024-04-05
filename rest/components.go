package rest

import (
	"html/template"
	"net/http"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/player"
	sessionData "github.com/densestvoid/the-amazing-race-score-tracker/data/session"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/session"
	"github.com/go-chi/chi/v5"
)

func InitComponentTemplate(filename string) *template.Template {
	return tar.InitTemplate(filename)
}

var userButtonTemplate = InitComponentTemplate("components/user-button.html")

type ComponentEndpoints struct {
	sessionManager *session.Manager
	playerRepo     player.Repository
}

func NewComponentEndpoints(sessionManager *session.Manager, playerRepo player.Repository) *ComponentEndpoints {
	return &ComponentEndpoints{
		sessionManager: sessionManager,
		playerRepo:     playerRepo,
	}
}

func (e *ComponentEndpoints) NewMux() func(chi.Router) {
	return func(r chi.Router) {
		r.Route("/user", func(r chi.Router) {
			r.Use(NewSessionMiddleware(e.sessionManager))

			r.Get("/button", e.GetUserButton)
		})
	}
}

func (e *ComponentEndpoints) GetUserButton(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(sessionData.Session)

	player, err := e.playerRepo.GetPlayer(r.Context(), s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := userButtonTemplate.Execute(w, map[string]interface{}{
		"Player": player,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
