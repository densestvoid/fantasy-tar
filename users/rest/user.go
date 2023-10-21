package users

import (
	"net/http"

	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	userTemplate = InitTemplate("user.html")
)

func NewUserMux(repo *users.Repository, authorizer *Authorizer) func(chi.Router) {
	return func(r chi.Router) {
		r.Get("/", authorizer.Authorize(GetUserEndpoint(repo)))
		r.Patch("/email", authorizer.Authorize(PatchUserEmailEndpoint(repo)))
		r.Patch("/password", authorizer.Authorize(PatchUserPasswordEndpoint(repo)))
	}
}

func GetUserEndpoint(repo *users.Repository) Authorized {
	return func(session users.Session) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := userTemplate.Execute(w, session, nil); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func PatchUserEmailEndpoint(repo *users.Repository) Authorized {
	return func(session users.Session) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			user, err := repo.GetUserByID(r.Context(), session.User.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			user.Email = r.PostFormValue("email")

			if err := repo.UpdateUser(r.Context(), user); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusOK)
		}
	}
}

func PatchUserPasswordEndpoint(repo *users.Repository) Authorized {
	return func(session users.Session) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			user, err := repo.GetUserByID(r.Context(), session.User.ID)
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

			if err := repo.UpdateUser(r.Context(), user); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusOK)
		}
	}
}
