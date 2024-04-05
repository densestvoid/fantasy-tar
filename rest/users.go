package rest

import (
	"net/http"

	"github.com/densestvoid/the-amazing-race-score-tracker/data/session"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/user"
	"github.com/go-chi/chi/v5"
)

var (
	userTemplate = InitSessionTemplate("user.html")
)

type UserEndpoints struct {
	sessionMiddleware func(next http.Handler) http.Handler
	userManager       *user.Manager
}

func NewUserEndpoints(
	sessionMiddleware func(next http.Handler) http.Handler,
	userManager *user.Manager,
) *UserEndpoints {
	return &UserEndpoints{
		sessionMiddleware: sessionMiddleware,
		userManager:       userManager,
	}
}

func (e *UserEndpoints) NewMux() func(chi.Router) {
	return func(r chi.Router) {
		r.Use(e.sessionMiddleware)

		r.Get("/", e.GetUser)
		r.Patch("/email", e.PatchUserEmail)
		r.Patch("/password", e.PatchUserPassword)
	}
}

func (e *UserEndpoints) GetUser(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionCtxKey{}).(session.Session)

	user, err := e.userManager.GetUserByID(r.Context(), session.UserID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := userTemplate.Execute(w, user); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *UserEndpoints) PatchUserEmail(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionCtxKey{}).(session.Session)

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	email := r.PostFormValue("email")

	if err := e.userManager.UpdateUserEmail(r.Context(), session.UserID, email); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *UserEndpoints) PatchUserPassword(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionCtxKey{}).(session.Session)

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	currentPassword := r.PostFormValue("current-password")

	newPassword := r.PostFormValue("new-password")
	confirmPassword := r.PostFormValue("confirm-password")
	if newPassword != confirmPassword {
		http.Error(w, "new password mismatch", http.StatusInternalServerError)
		return
	}

	if err := e.userManager.UpdateUserPassword(r.Context(), session.UserID, currentPassword, newPassword); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
