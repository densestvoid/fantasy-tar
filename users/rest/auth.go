package users

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
)

var (
	loginTemplate  = tar.InitTemplate("base.html", "unauthed-base.html", "login.html")
	signupTemplate = tar.InitTemplate("base.html", "unauthed-base.html", "signup.html")
)

func NewAuthMux(repo *users.Repository, authorizer *Authorizer) func(chi.Router) {
	return func(r chi.Router) {
		r.Route("/login", func(r chi.Router) {
			r.Get("/", GetLogin(repo))
			r.Post("/", PostLogin(repo))
		})

		r.Route("/signup", func(r chi.Router) {
			r.Get("/", GetSignup(repo))
			r.Post("/", PostSignup(repo))
		})

		r.Post("/logout", authorizer.Authorize(PostLogout(repo)))
		r.Post("/admin", authorizer.Authorize(PostAdmin(repo)))
	}
}

func GetLogin(repo *users.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		if _, err := repo.GetSession(r.Context(), sessionID); err != nil {
			if err := loginTemplate.Execute(w, nil); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func PostLogin(repo *users.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		user, err := repo.GetUserByEmail(r.Context(), r.PostFormValue("email"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(r.PostFormValue("password"))); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		sessionID, err := repo.CreateSession(r.Context(), user.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "SessionID",
			Value:    sessionID.String(),
			Path:     "/",
			Expires:  time.Now().Add(time.Hour * 24 * 7), // Session expires in 1 week
			SameSite: http.SameSiteLaxMode,
		})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func GetSignup(repo *users.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		if _, err := repo.GetSession(r.Context(), sessionID); err != nil {
			if err := signupTemplate.Execute(w, nil); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

const HashingCost = 10

func PostSignup(repo *users.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		password := r.PostFormValue("password")
		passwordConfirmation := r.PostFormValue("password-confirmation")
		if password != passwordConfirmation {
			http.Error(w, "password mismatch", http.StatusInternalServerError)
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), HashingCost)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		userID, err := repo.CreateUser(r.Context(), users.User{
			Email:          r.PostFormValue("email"),
			HashedPassword: string(hashedPassword),
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		name := r.PostFormValue("name")
		if _, err := repo.CreatePlayer(r.Context(), users.Player{
			UserID: userID,
			Name:   name,
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
	}
}

func PostLogout(repo *users.Repository) Authorized {
	return func(session users.Session) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := repo.DeleteSession(r.Context(), session.ID); err != nil {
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
	}
}

func PostAdmin(repo *users.Repository) Authorized {
	return func(session users.Session) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			session.AdminEnabled = !session.AdminEnabled

			if err := repo.UpdateSession(r.Context(), session); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
		}
	}
}
