package rest

import (
	"html/template"
	"net/http"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/player"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/session"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/user"
	"github.com/go-chi/chi/v5"
)

func InitComponentTemplate(filename string) *template.Template {
	return tar.InitTemplate(filename)
}

var userButtonTemplate = InitComponentTemplate("components/user-button.html")

type ComponentEndpoints struct {
	sessionManager *session.Manager
	userManager    *user.Manager
	playerRepo     player.Repository
}

func NewComponentEndpoints(sessionManager *session.Manager, userManager *user.Manager, playerRepo player.Repository) *ComponentEndpoints {
	return &ComponentEndpoints{
		sessionManager: sessionManager,
		userManager:    userManager,
		playerRepo:     playerRepo,
	}
}

func (e *ComponentEndpoints) NewMux() func(chi.Router) {
	return func(r chi.Router) {
		r.Route("/user", func(r chi.Router) {
			r.Use(NewSessionMiddleware(e.sessionManager, e.userManager))

			r.Get("/button", e.GetUserButton)
		})
	}
}

func (e *ComponentEndpoints) GetUserButton(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(Session)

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
