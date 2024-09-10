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

var menuTemplate = InitComponentTemplate("components/menu.html")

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
	sessionMiddleware := NewSessionMiddleware(e.sessionManager, e.userManager)

	return func(r chi.Router) {
		r.With(sessionMiddleware).Get("/menu", e.GetMenuComponent)

		r.Route("/user", func(r chi.Router) {
			r.Use(sessionMiddleware)

		})
	}
}

func (e *ComponentEndpoints) GetMenuComponent(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionCtxKey{}).(Session)

	if err := menuTemplate.Execute(w, map[string]any{
		"Session": session,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
