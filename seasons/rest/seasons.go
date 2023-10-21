package rest

import (
	"net/http"

	"github.com/densestvoid/the-amazing-race-score-tracker/seasons"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	usersrest "github.com/densestvoid/the-amazing-race-score-tracker/users/rest"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Seasoner struct {
	repo       *seasons.Repository
	authorizer *usersrest.Authorizer
}

func NewSeasoner(repo *seasons.Repository, authorizer *usersrest.Authorizer) *Seasoner {
	return &Seasoner{
		repo:       repo,
		authorizer: authorizer,
	}
}

type Seasoned func(session users.Session, season seasons.Season) http.HandlerFunc

func (s *Seasoner) Season(f Seasoned) http.HandlerFunc {
	return s.authorizer.Authorize(func(session users.Session) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			seasonID, err := uuid.Parse(chi.URLParam(r, "season-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			season, err := s.repo.GetWithPlayerPerspective(r.Context(), seasonID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			f(session, season)(w, r)
		}
	})
}
