package users

import (
	"html/template"
	"io"
	"net/http"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	"github.com/google/uuid"
)

type Authorizer struct {
	repo *users.Repository
}

func NewAuthorizer(repo *users.Repository) *Authorizer {
	return &Authorizer{
		repo: repo,
	}
}

type Authorized func(session users.Session) http.HandlerFunc

func (a *Authorizer) Authorize(f Authorized) http.HandlerFunc {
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

		session, err := a.repo.GetSession(r.Context(), sessionID)
		if err != nil {
			http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
			return
		}

		f(session)(w, r)
	})
}

type SessionTemplate struct {
	*template.Template
}

type sessionData struct {
	Session users.Session
	Data    any
}

func (t *SessionTemplate) Execute(wr io.Writer, session users.Session, data any) error {
	return t.Template.Execute(wr, sessionData{
		Session: session,
		Data:    data,
	})
}

func InitTemplate(filename string) SessionTemplate {
	return SessionTemplate{
		Template: tar.InitTemplate("base.html", "authed-base.html", filename),
	}
}
