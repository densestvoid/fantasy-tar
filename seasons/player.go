package seasons

import (
	"net/http"

	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type SeasonPlayerEndpoint struct {
	users.AuthorizedResource

	repo *Repository
}

func (e *SeasonPlayerEndpoint) Get(w http.ResponseWriter, r *http.Request, session users.Session) {
	switch session.AdminEnabled {
	case false:
		e.GetWithoutAdmin(w, r, session)
	case true:
		e.GetWithAdmin(w, r, session)
	}
}

func (e *SeasonPlayerEndpoint) GetWithoutAdmin(w http.ResponseWriter, r *http.Request, session users.Session) {
	seasonID, err := uuid.Parse(chi.URLParam(r, "season-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	season, err := e.repo.GetWithPlayerPerspective(r.Context(), seasonID, session.Player.ID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	viewOnly, err := e.repo.SeasonViewOnly(r.Context(), seasonID, session.Player.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	playerID, err := uuid.Parse(chi.URLParam(r, "player-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	playerSeason, err := e.repo.GetPlayerSeason(r.Context(), seasonID, playerID, session.Player.ID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	if playerID == session.Player.ID {
		if err := seasonTemplate.Execute(w, session, struct {
			Season       Season
			PlayerSeason PlayerSeason
		}{
			Season:       season,
			PlayerSeason: playerSeason,
		}); err != nil {
			w.WriteHeader(500)
			w.Write([]byte(err.Error()))
			return
		}
	} else {
		if err := seasonViewTemplate.Execute(w, session, struct {
			Season       Season
			ViewOnly     bool
			PlayerSeason PlayerSeason
		}{
			Season:       season,
			ViewOnly:     viewOnly,
			PlayerSeason: playerSeason,
		}); err != nil {
			w.WriteHeader(500)
			w.Write([]byte(err.Error()))
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (e *SeasonPlayerEndpoint) GetWithAdmin(w http.ResponseWriter, r *http.Request, session users.Session) {
	seasonID, err := uuid.Parse(chi.URLParam(r, "season-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	season, err := e.repo.GetWithPlayerPerspective(r.Context(), seasonID, session.Player.ID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	if err := seasonAdminTemplate.Execute(w, session, season); err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}
	w.WriteHeader(http.StatusOK)
}
