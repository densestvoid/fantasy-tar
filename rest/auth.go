package rest

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	dataSession "github.com/densestvoid/the-amazing-race-score-tracker/data/session"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/session"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/user"
)

var (
	loginTemplate  = tar.InitTemplate("base.html", "unauthed-base.html", "login.html")
	signupTemplate = tar.InitTemplate("base.html", "unauthed-base.html", "signup.html")
)

type AuthEndpoint struct {
	sessionMiddleware func(next http.Handler) http.Handler
	userManager       *user.Manager
	sessionManager    *session.Manager
}

func NewAuthEndpoints(
	sessionMiddleware func(next http.Handler) http.Handler,
	userManager *user.Manager,
	sessionManager *session.Manager,
) *AuthEndpoint {
	return &AuthEndpoint{
		sessionMiddleware: sessionMiddleware,
		userManager:       userManager,
		sessionManager:    sessionManager,
	}
}

func (e *AuthEndpoint) NewMux() func(chi.Router) {
	return func(r chi.Router) {
		r.Route("/login", func(r chi.Router) {
			r.Get("/", e.GetLogin)
			r.Post("/", e.PostLogin)
		})

		r.Route("/signup", func(r chi.Router) {
			r.Get("/", e.GetSignup)
			r.Post("/", e.PostSignup)
		})

		r.With(e.sessionMiddleware).Post("/logout", e.PostLogout)
	}
}

func (e *AuthEndpoint) GetLogin(w http.ResponseWriter, r *http.Request) {
	sessionCookie, err := r.Cookie("SessionID")
	if err != nil {
		if err := loginTemplate.Execute(w, nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	sessionID, err := uuid.Parse(sessionCookie.Value)
	if err != nil {
		if err := loginTemplate.Execute(w, nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if _, err := e.sessionManager.GetSession(r.Context(), sessionID); err != nil {
		if err := loginTemplate.Execute(w, nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (e *AuthEndpoint) PostLogin(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	email := r.PostFormValue("email")
	password := r.PostFormValue("password")

	sessionID, err := e.sessionManager.Authenticate(r.Context(), email, password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "SessionID",
		Value:    sessionID.String(),
		Path:     "/",
		Expires:  time.Now().Add(time.Hour * 24 * 8), // Session expires in 1 week and 1 day
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (e *AuthEndpoint) GetSignup(w http.ResponseWriter, r *http.Request) {
	sessionCookie, err := r.Cookie("SessionID")
	if err != nil {
		if err := signupTemplate.Execute(w, nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	sessionID, err := uuid.Parse(sessionCookie.Value)
	if err != nil {
		if err := signupTemplate.Execute(w, nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if _, err := e.sessionManager.GetSession(r.Context(), sessionID); err != nil {
		if err := signupTemplate.Execute(w, nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (e *AuthEndpoint) PostSignup(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	name := r.PostFormValue("name")
	email := r.PostFormValue("email")
	password := r.PostFormValue("password")
	passwordConfirmation := r.PostFormValue("password-confirmation")
	if password != passwordConfirmation {
		http.Error(w, "password mismatch", http.StatusInternalServerError)
		return
	}

	_, err := e.userManager.CreateUser(r.Context(), name, email, password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
}

func (e *AuthEndpoint) PostLogout(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionCtxKey{}).(dataSession.Session)

	if err := e.sessionManager.DeleteSession(r.Context(), session.ID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:    "SessionID",
		Value:   "",
		Path:    "/",
		Expires: time.Now(),
	})
	http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
}

// TODO: Admin enabled removed from session, create user roles
// that grant access to admin controls
