package users

import (
	"context"
	"html/template"
	"io"
	"net/http"

	"github.com/google/uuid"
)

type AuthorizedResourcer interface {
	Get(w http.ResponseWriter, r *http.Request, session Session)
	Post(w http.ResponseWriter, r *http.Request, session Session)
	Patch(w http.ResponseWriter, r *http.Request, session Session)
	Delete(w http.ResponseWriter, r *http.Request, session Session)
}

type AuthorizedResource struct{}

func (AuthorizedResource) Get(w http.ResponseWriter, r *http.Request, session Session) {
	http.NotFound(w, r)
}

func (AuthorizedResource) Post(w http.ResponseWriter, r *http.Request, session Session) {
	http.NotFound(w, r)
}

func (AuthorizedResource) Patch(w http.ResponseWriter, r *http.Request, session Session) {
	http.NotFound(w, r)
}

func (AuthorizedResource) Delete(w http.ResponseWriter, r *http.Request, session Session) {
	http.NotFound(w, r)
}

type SessionContextKey struct{}

func NewAuthorizerMiddleware(repo *Repository) func(next http.Handler) http.Handler {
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

			session, err := repo.GetSession(r.Context(), sessionID)
			if err != nil {
				http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
				return
			}

			ctx := context.WithValue(r.Context(), SessionContextKey{}, session)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Authorized(resource AuthorizedResourcer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := r.Context().Value(SessionContextKey{}).(Session)
		if !ok {
			panic("this endpoint should be guarded with an auth middleware")
		}

		switch r.Method {
		case http.MethodGet:
			resource.Get(w, r, session)
		case http.MethodPost:
			resource.Post(w, r, session)
		case http.MethodPatch:
			resource.Patch(w, r, session)
		case http.MethodDelete:
			resource.Delete(w, r, session)
		}
	}
}

type SessionTemplate struct {
	*template.Template
}

type sessionData struct {
	Session Session
	Data    any
}

func (t *SessionTemplate) Execute(wr io.Writer, session Session, data any) error {
	return t.Template.Execute(wr, sessionData{
		Session: session,
		Data:    data,
	})
}
