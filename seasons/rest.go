package seasons

import (
	"fmt"
	"net/http"
	"strconv"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

var seasonsTemplate = tar.InitTemplate("base.html", "seasons.html")
var seasonsAdminTemplate = tar.InitTemplate("base.html", "seasons-admin.html")
var seasonTemplate = tar.InitTemplate("base.html", "season.html")
var seasonAdminTemplate = tar.InitTemplate("base.html", "season-admin.html")
var legTemplate = tar.InitTemplate("base.html", "season-leg.html")
var placementFormTemplate = tar.InitTemplate("season-leg-placement-form.html")
var rankTemplate = tar.InitTemplate("base.html", "rank.html")
var leaderboardTemplate = tar.InitTemplate("base.html", "season-leaderboard.html")

/*

Score table labels
space between table halves
*/

func NewMux(repo *Repository, authMiddleware func(http.Handler) http.Handler) func(chi.Router) {
	return func(r chi.Router) {
		r.Use(authMiddleware)

		r.Get("/", users.Authorized(&SeasonsEndpoint{}))

		r.HandleFunc("/create", func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
				return
			}

			number, err := strconv.ParseInt(r.PostFormValue("season-number"), 10, 8)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
				return
			}

			player := Season{Number: int(number)}
			if _, err := repo.Create(r.Context(), player); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
				return
			}

			w.Header().Add("HX-Trigger", "season-update")
			w.WriteHeader(200)
		})

		r.HandleFunc("/list", func(w http.ResponseWriter, r *http.Request) {
			seasons, err := repo.List(r.Context())
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			if err := tar.ListTemplate.Execute(w, tar.List[Season]{
				Endpoint: "/seasons/season",
				Items:    seasons,
			}); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			w.WriteHeader(200)
		})

		r.HandleFunc("/season", users.Authorized(&SeasonEndpoint{repo: repo}))

		r.HandleFunc("/{season-id}/player/{player-id}", users.Authorized(&SeasonPlayerEndpoint{repo: repo}))

		r.HandleFunc("/team/create", func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			seasonID, err := uuid.Parse(r.PostFormValue("season-id"))
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			partnerA := r.PostFormValue("partnerA")
			partnerB := r.PostFormValue("partnerB")

			if _, err := repo.CreateTeam(r.Context(), seasonID, Team{
				PartnerA: partnerA,
				PartnerB: partnerB,
			}); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			w.Header().Add("HX-Trigger", "season-update")
			w.WriteHeader(200)
		})

		r.HandleFunc("/team/list", func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			seasonID, err := uuid.Parse(r.FormValue("id"))
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			season, err := repo.Get(r.Context(), seasonID)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			teams, err := repo.ListTeams(r.Context(), season)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			tar.ListTemplate.Execute(w, tar.List[Team]{
				Endpoint: "team",
				Items:    teams,
			})

			w.WriteHeader(200)
		})

		r.HandleFunc("/leg/create", func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			seasonID, err := uuid.Parse(r.PostFormValue("season-id"))
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			season, err := repo.Get(r.Context(), seasonID)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			number, err := strconv.ParseInt(r.PostFormValue("number"), 10, 8)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			locale := r.PostFormValue("locale")

			weight, err := strconv.ParseInt(r.PostFormValue("weight"), 10, 8)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			if _, err := repo.CreateLeg(r.Context(), season, Leg{
				Number: int(number),
				Locale: locale,
				Weight: int(weight),
			}); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			w.Header().Add("HX-Trigger", "leg-update")
			w.WriteHeader(200)
		})

		r.HandleFunc("/leg/list", func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			seasonID, err := uuid.Parse(r.FormValue("id"))
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			season, err := repo.Get(r.Context(), seasonID)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			legs, err := repo.ListLegs(r.Context(), season)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			tar.ListTemplate.Execute(w, tar.List[Leg]{
				Endpoint: "leg",
				Items:    legs,
			})

			w.WriteHeader(200)
		})

		r.HandleFunc("/leg", func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			legID, err := uuid.Parse(r.FormValue("id"))
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			leg, err := repo.GetLeg(r.Context(), legID)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			season, err := repo.Get(r.Context(), leg.SeasonID)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			teams, err := repo.ListLegTeamsNotPlaced(r.Context(), leg)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			if err := legTemplate.Execute(w, struct {
				Season Season
				Leg    Leg
				Teams  []Team
			}{
				Season: season,
				Leg:    leg,
				Teams:  teams,
			}); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			w.WriteHeader(200)
		})

		r.HandleFunc("/leg/placement/create", func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				if err := r.ParseForm(); err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
				}

				legID, err := uuid.Parse(r.FormValue("id"))
				if err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
				}

				leg, err := repo.GetLeg(r.Context(), legID)
				if err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
				}

				teams, err := repo.ListLegTeamsNotPlaced(r.Context(), leg)
				if err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
				}

				if err := placementFormTemplate.Execute(w, struct {
					Leg   Leg
					Teams []Team
				}{
					Leg:   leg,
					Teams: teams,
				}); err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
				}

				w.WriteHeader(200)
			case http.MethodPost:
				if err := r.ParseForm(); err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
				}

				legID, err := uuid.Parse(r.PostFormValue("leg-id"))
				if err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
				}

				leg, err := repo.GetLeg(r.Context(), legID)
				if err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
				}

				teamID, err := uuid.Parse(r.PostFormValue("team-id"))
				if err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
				}

				team, err := repo.GetTeam(r.Context(), teamID)
				if err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
				}

				place, err := strconv.ParseInt(r.PostFormValue("place"), 10, 8)
				if err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
				}

				winner := r.PostFormValue("winner") == "on"
				eliminated := r.PostFormValue("eliminated") == "on"

				if _, err := repo.CreatePlacement(r.Context(), leg, team, Placement{
					Place:      int(place),
					Winner:     winner,
					Eliminated: eliminated,
				}); err != nil {
					w.WriteHeader(500)
					w.Write([]byte(err.Error()))
				}

				w.Header().Add("HX-Trigger", "leg-update")
				w.WriteHeader(200)
			}
		})

		r.HandleFunc("/leg/placement/list", func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			legID, err := uuid.Parse(r.FormValue("id"))
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			leg, err := repo.GetLeg(r.Context(), legID)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			placements, err := repo.ListPlacements(r.Context(), leg)
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			if err := tar.ListTemplate.Execute(w, tar.List[ListedPlacement]{
				Endpoint: "placement",
				Items:    placements,
			}); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
			}

			w.WriteHeader(200)
		})

		r.HandleFunc("/leg/rank", users.Authorized(&SeasonLegTeamRankEndpoint{repo: repo}))

		r.HandleFunc("/leg/reveal", users.Authorized(&SeasonLegRevealEndpoint{repo: repo}))

		r.HandleFunc("/{season-id}/leaderboard", users.Authorized(&SeasonLeaderboardEndpoint{repo: repo}))
	}
}

type SeasonsEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonsEndpoint) Get(w http.ResponseWriter, r *http.Request, session users.Session) {
	switch session.AdminEnabled {
	case false:
		e.GetWithoutAdmin(w, r, session)
	case true:
		e.GetWithAdmin(w, r, session)
	}
}

func (e *SeasonsEndpoint) GetWithoutAdmin(w http.ResponseWriter, r *http.Request, session users.Session) {
	if err := seasonsTemplate.Execute(w, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(200)
}

func (e *SeasonsEndpoint) GetWithAdmin(w http.ResponseWriter, r *http.Request, session users.Session) {
	if err := seasonsAdminTemplate.Execute(w, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(200)
}

type SeasonEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonEndpoint) Get(w http.ResponseWriter, r *http.Request, session users.Session) {
	switch session.AdminEnabled {
	case false:
		e.GetWithoutAdmin(w, r, session)
	case true:
		e.GetWithAdmin(w, r, session)
	}
}

func (e *SeasonEndpoint) GetWithoutAdmin(w http.ResponseWriter, r *http.Request, session users.Session) {
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	seasonID, err := uuid.Parse(r.FormValue("id"))
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	season, err := e.repo.GetWithPlayerPerspective(r.Context(), seasonID, session.PlayerID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	playerSeason, err := e.repo.GetPlayerSeason(r.Context(), seasonID, session.PlayerID, session.PlayerID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	if err := seasonTemplate.Execute(w, struct {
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

	w.WriteHeader(200)
}

func (e *SeasonEndpoint) GetWithAdmin(w http.ResponseWriter, r *http.Request, session users.Session) {
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	seasonID, err := uuid.Parse(r.FormValue("id"))
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	season, err := e.repo.GetWithPlayerPerspective(r.Context(), seasonID, session.PlayerID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	if err := seasonAdminTemplate.Execute(w, season); err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}
	w.WriteHeader(200)
}

type SeasonLegTeamRankEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonLegTeamRankEndpoint) Get(w http.ResponseWriter, r *http.Request, session users.Session) {
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	legID, err := uuid.Parse(r.FormValue("id"))
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	leg, err := e.repo.GetLeg(r.Context(), legID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	teams, err := e.repo.ListLegTeams(r.Context(), leg)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	if err := rankTemplate.Execute(w, struct {
		LegID uuid.UUID
		Teams []Team
	}{
		LegID: legID,
		Teams: teams,
	}); err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	w.WriteHeader(200)
}

func (e *SeasonLegTeamRankEndpoint) Post(w http.ResponseWriter, r *http.Request, session users.Session) {
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	legID, err := uuid.Parse(r.PostFormValue("leg-id"))
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	leg, err := e.repo.GetLeg(r.Context(), legID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	predictionID, err := e.repo.CreatePrediction(r.Context(), session.PlayerID, legID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	teamIDs := r.PostForm["teams"]

	for i, teamIDStr := range teamIDs {
		teamID, err := uuid.Parse(teamIDStr)
		if err != nil {
			w.WriteHeader(500)
			w.Write([]byte(err.Error()))
			return
		}

		if _, err := e.repo.CreateRanking(r.Context(), predictionID, teamID, i+1); err != nil {
			w.WriteHeader(500)
			w.Write([]byte(err.Error()))
			return
		}
	}

	http.Redirect(w, r, fmt.Sprintf("/seasons/season?id=%s", leg.SeasonID), http.StatusSeeOther)
}

type SeasonLegRevealEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonLegRevealEndpoint) Post(w http.ResponseWriter, r *http.Request, session users.Session) {
	legID, err := uuid.Parse(r.FormValue("id"))
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	leg, err := e.repo.GetLeg(r.Context(), legID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	prediction, err := e.repo.GetPrediction(r.Context(), session.PlayerID, legID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	prediction.Revealed = true

	if err := e.repo.UpdatePrediction(r.Context(), prediction); err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/seasons/season?id=%s", leg.SeasonID), http.StatusSeeOther)
}

type SeasonLeaderboardEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

type SeasonPlayer struct {
	PlayerID   uuid.UUID
	PlayerName string

	Total int

	Legs []SeasonPlayerLeg
}

type SeasonPlayerLeg struct {
	LegID     uuid.UUID
	LegNumber int

	Score int
}

func (e *SeasonLeaderboardEndpoint) Get(w http.ResponseWriter, r *http.Request, session users.Session) {
	seasonID, err := uuid.Parse(chi.URLParam(r, "season-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	season, err := e.repo.GetWithPlayerPerspective(r.Context(), seasonID, session.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	seasonPlayers, err := e.repo.GetPlayersWithPlayerPerspective(r.Context(), seasonID, session.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := leaderboardTemplate.Execute(w, struct {
		Season  Season
		Players []SeasonPlayer
	}{
		Season:  season,
		Players: seasonPlayers,
	}); err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	w.WriteHeader(200)
}
