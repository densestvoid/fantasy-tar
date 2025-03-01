package rest

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	userData "github.com/densestvoid/the-amazing-race-score-tracker/data/user"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/deleter"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/player"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/user"
)

var (
	userTemplate        = InitSessionTemplate("user.html")
	manageUsersTemplate = InitSessionTemplate("manage-users.html")
)

type UserEndpoints struct {
	sessionMiddleware func(next http.Handler) http.Handler
	userManager       *user.Manager
	playerManager     *player.Manager
	deleterService    *deleter.Deleter
}

func NewUserEndpoints(
	sessionMiddleware func(next http.Handler) http.Handler,
	userManager *user.Manager,
	playerManager *player.Manager,
	deleterService *deleter.Deleter,
) *UserEndpoints {
	return &UserEndpoints{
		sessionMiddleware: sessionMiddleware,
		userManager:       userManager,
		playerManager:     playerManager,
		deleterService:    deleterService,
	}
}

func (e *UserEndpoints) NewMux() func(chi.Router) {
	return func(r chi.Router) {
		r.Use(e.sessionMiddleware)

		r.Get("/", e.GetManageUsersEndpoint)

		r.Route("/{user-id}", func(r chi.Router) {
			r.Use(NewUserMiddleware(e.userManager))

			r.Get("/", e.GetUser)
			r.Delete("/", e.DeleteUser)
			r.Patch("/email", e.PatchUserEmail)
			r.Patch("/password", e.PatchUserPassword)
			r.Post("/role", e.PostRole)
		})
	}
}

func (e *UserEndpoints) GetUser(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionCtxKey{}).(Session)
	user := r.Context().Value(UserCtxKey{}).(userData.User)

	if session.UserID != user.ID {
		if permitted, err := e.userManager.IsUserPermitted(r.Context(), session.UserID, userData.PermissionManageUsers); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		} else if !permitted {
			http.Error(w, "You lack the permissions to manage users.", http.StatusUnauthorized)
			return
		}
	}

	player, err := e.playerManager.GetPlayerWithUserID(r.Context(), user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := userTemplate.Execute(w, map[string]any{
		"Session": session,
		"User":    user,
		"Player":  player,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *UserEndpoints) DeleteUser(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionCtxKey{}).(Session)
	user := r.Context().Value(UserCtxKey{}).(userData.User)

	if !session.CanManageUsers {
		http.Error(w, "You lack the permissions to manage users", http.StatusUnauthorized)
		return
	}

	if err := e.deleterService.DeleteUser(r.Context(), user.ID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *UserEndpoints) GetManageUsersEndpoint(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionCtxKey{}).(Session)

	if permitted, err := e.userManager.IsUserPermitted(r.Context(), session.UserID, userData.PermissionManageUsers); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else if !permitted {
		http.Error(w, "You lack the permissions to manage users.", http.StatusUnauthorized)
		return
	}

	users, err := e.userManager.ListUsers(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	roles, err := e.userManager.ListRoles(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := manageUsersTemplate.Execute(w, map[string]any{
		"Users": users,
		"Roles": roles,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *UserEndpoints) PatchUserEmail(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionCtxKey{}).(Session)
	user := r.Context().Value(UserCtxKey{}).(userData.User)

	if session.UserID != user.ID {
		if permitted, err := e.userManager.IsUserPermitted(r.Context(), session.UserID, userData.PermissionManageUsers); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		} else if !permitted {
			http.Error(w, "You lack the permissions to manage users.", http.StatusUnauthorized)
			return
		}
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	email := r.PostFormValue("email")

	if err := e.userManager.UpdateUserEmail(r.Context(), user.ID, email); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *UserEndpoints) PatchUserPassword(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionCtxKey{}).(Session)
	user := r.Context().Value(UserCtxKey{}).(userData.User)

	if session.UserID != user.ID {
		if permitted, err := e.userManager.IsUserPermitted(r.Context(), session.UserID, userData.PermissionManageUsers); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		} else if !permitted {
			http.Error(w, "You lack the permissions to manage users.", http.StatusUnauthorized)
			return
		}
	}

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

	if err := e.userManager.UpdateUserPassword(r.Context(), session.UserID, user.ID, currentPassword, newPassword); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *UserEndpoints) PostRole(w http.ResponseWriter, r *http.Request) {
	session := r.Context().Value(SessionCtxKey{}).(Session)
	user := r.Context().Value(UserCtxKey{}).(userData.User)

	if permitted, err := e.userManager.IsUserPermitted(r.Context(), session.UserID, userData.PermissionManageUsers); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else if !permitted {
		http.Error(w, "You lack the permissions to manage users.", http.StatusUnauthorized)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	roleID, err := uuid.Parse(r.PostFormValue("role-id"))
	if err != nil {
		roleID = uuid.Nil
	}

	if err := e.userManager.SetUserRole(r.Context(), user.ID, roleID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
