package users

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
)

var playersTemplate = tar.InitTemplate("base.html", "players.html")
var userTemplate = SessionTemplate{tar.InitTemplate("base.html", "user.html")}
var loginTemplate = tar.InitTemplate("login.html")
var signupTemplate = tar.InitTemplate("signup.html")

func NewUserMux(repo *Repository, authMiddleware func(http.Handler) http.Handler) func(chi.Router) {
	return func(r chi.Router) {
		r.Use(authMiddleware)

		r.HandleFunc("/", Authorized(&UserEndpoint{repo: repo}))

		r.HandleFunc("/email", Authorized(&UserEmailEndpoint{repo: repo}))

		r.HandleFunc("/password", Authorized(&UserPasswordEndpoint{repo: repo}))
	}
}

type UserEndpoint struct {
	AuthorizedResource
	repo *Repository
}

func (e *UserEndpoint) Get(w http.ResponseWriter, r *http.Request, session Session) {
	if err := userTemplate.Execute(w, session, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

type UserEmailEndpoint struct {
	AuthorizedResource
	repo *Repository
}

func (e *UserEmailEndpoint) Patch(w http.ResponseWriter, r *http.Request, session Session) {
	user, err := e.repo.GetUserByID(r.Context(), session.User.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	user.Email = r.PostFormValue("email")

	if err := e.repo.UpdateUser(r.Context(), user); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

type UserPasswordEndpoint struct {
	AuthorizedResource
	repo *Repository
}

func (e *UserPasswordEndpoint) Patch(w http.ResponseWriter, r *http.Request, session Session) {
	user, err := e.repo.GetUserByID(r.Context(), session.User.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(r.PostFormValue("current-password"))); err != nil {
		http.Error(w, "new password mismatch", http.StatusInternalServerError)
		return
	}

	newPassword := r.PostFormValue("new-password")
	confirmPassword := r.PostFormValue("confirm-password")
	if newPassword != confirmPassword {
		http.Error(w, "new password mismatch", http.StatusInternalServerError)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), HashingCost)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	user.HashedPassword = string(hashedPassword)

	if err := e.repo.UpdateUser(r.Context(), user); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func NewPlayerMux(repo *Repository, authMiddleware func(http.Handler) http.Handler) func(chi.Router) {
	return func(r chi.Router) {
		r.Use(authMiddleware)

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			if err := playersTemplate.Execute(w, nil); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusOK)
		})

		r.Get("/create", func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
				return
			}

			player := Player{Name: r.PostFormValue("player-name")}
			if _, err := repo.CreatePlayer(r.Context(), player); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
				return
			}

			w.Header().Add("HX-Trigger", "player-update")
			w.WriteHeader(http.StatusOK)
		})

		r.Get("/list", func(w http.ResponseWriter, r *http.Request) {
			players, err := repo.ListPlayers(r.Context())
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			if err := tar.ListTemplate.Execute(w, tar.List[Player]{
				Endpoint: "player",
				Items:    players,
			}); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			w.WriteHeader(http.StatusOK)
		})

		r.HandleFunc("/name", Authorized(&PlayerNameEndpoint{repo: repo}))
	}
}

type PlayerNameEndpoint struct {
	AuthorizedResource
	repo *Repository
}

func (e *PlayerNameEndpoint) Patch(w http.ResponseWriter, r *http.Request, session Session) {
	player, err := e.repo.GetPlayer(r.Context(), session.Player.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	player.Name = r.PostFormValue("name")

	if err := e.repo.UpdatePlayer(r.Context(), player); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func NewAuthMux(repo *Repository) func(chi.Router) {
	return func(r chi.Router) {
		r.Route("/login", func(r chi.Router) {
			r.Get("/", func(w http.ResponseWriter, r *http.Request) {
				sessionCookie, err := r.Cookie("SessionID")
				if err != nil {
					loginTemplate.Execute(w, nil)
					w.WriteHeader(http.StatusOK)
					return
				}

				sessionID, err := uuid.Parse(sessionCookie.Value)
				if err != nil {
					loginTemplate.Execute(w, nil)
					w.WriteHeader(http.StatusOK)
					return
				}

				if _, err := repo.GetSession(r.Context(), sessionID); err != nil {
					loginTemplate.Execute(w, nil)
					w.WriteHeader(http.StatusOK)
					return
				}

				http.Redirect(w, r, "/", http.StatusSeeOther)
			})

			r.Post("/", func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					fmt.Println(err.Error())
					http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
					return
				}

				user, err := repo.GetUserByEmail(r.Context(), r.PostFormValue("email"))
				if err != nil {
					fmt.Println(err.Error())
					http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
					return
				}

				if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(r.PostFormValue("password"))); err != nil {
					fmt.Println(err.Error())
					http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
					return
				}

				sessionID, err := repo.CreateSession(r.Context(), user.ID)
				if err != nil {
					fmt.Println(err.Error())
					http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
					return
				}

				// Session expires are 1 week
				expiration := time.Now().Add(time.Hour * 24 * 7)

				http.SetCookie(w, &http.Cookie{
					Name:     "SessionID",
					Value:    sessionID.String(),
					Path:     "/",
					Expires:  expiration,
					SameSite: http.SameSiteLaxMode,
				})
				http.Redirect(w, r, "/", http.StatusSeeOther)
			})
		})

		r.Route("/signup", func(r chi.Router) {
			r.Get("/", func(w http.ResponseWriter, r *http.Request) {
				sessionCookie, err := r.Cookie("SessionID")
				if err != nil {
					signupTemplate.Execute(w, nil)
					w.WriteHeader(http.StatusOK)
					return
				}

				sessionID, err := uuid.Parse(sessionCookie.Value)
				if err != nil {
					signupTemplate.Execute(w, nil)
					w.WriteHeader(http.StatusOK)
					return
				}

				if _, err := repo.GetSession(r.Context(), sessionID); err != nil {
					signupTemplate.Execute(w, nil)
					w.WriteHeader(http.StatusOK)
					return
				}

				http.Redirect(w, r, "/", http.StatusSeeOther)
			})

			r.Post("/", func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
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
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
					return
				}

				userID, err := repo.CreateUser(r.Context(), User{
					Email:          r.PostFormValue("email"),
					HashedPassword: string(hashedPassword),
				})
				if err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
					return
				}

				name := r.PostFormValue("name")
				if _, err := repo.CreatePlayer(r.Context(), Player{
					UserID: userID,
					Name:   name,
				}); err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
					return
				}

				http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
			})
		})

		r.Route("/logout", func(r chi.Router) {
			r.Post("/", func(w http.ResponseWriter, r *http.Request) {
				sessionCookie, err := r.Cookie("SessionID")
				if err != nil {
					http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
					return
				}

				sessionID, err := uuid.Parse(sessionCookie.Value)
				if err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
					return
				}

				if err := repo.DeleteSession(r.Context(), sessionID); err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
					return
				}

				http.SetCookie(w, &http.Cookie{
					Name:    "SessionID",
					Value:   "",
					Path:    "/",
					Expires: time.Now(),
				})
				http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
			})
		})

		r.Route("/admin", func(r chi.Router) {
			r.Post("/", func(w http.ResponseWriter, r *http.Request) {
				sessionCookie, err := r.Cookie("SessionID")
				if err != nil {
					http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
					return
				}

				sessionID, err := uuid.Parse(sessionCookie.Value)
				if err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
					return
				}

				session, err := repo.GetSession(r.Context(), sessionID)
				if err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
					return
				}

				session.AdminEnabled = !session.AdminEnabled

				if err := repo.UpdateSession(r.Context(), session); err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
					return
				}

				http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
			})
		})
	}
}
