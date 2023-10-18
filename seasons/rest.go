package seasons

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
)

var seasonsTemplate = users.SessionTemplate{Template: tar.InitTemplate("base.html", "seasons.html")}
var seasonsListTemplate = tar.InitTemplate("seasons-list.html")
var seasonsAdminTemplate = users.SessionTemplate{Template: tar.InitTemplate("base.html", "seasons-admin.html")}
var seasonInitTemplate = users.SessionTemplate{Template: tar.InitTemplate("base.html", "season-init.html")}
var seasonTemplate = users.SessionTemplate{Template: tar.InitTemplate("base.html", "season.html")}
var seasonViewTemplate = users.SessionTemplate{Template: tar.InitTemplate("base.html", "season-view.html")}
var seasonAdminTemplate = users.SessionTemplate{Template: tar.InitTemplate("base.html", "season-admin.html")}
var legTemplate = users.SessionTemplate{Template: tar.InitTemplate("base.html", "season-leg.html")}
var placementFormTemplate = tar.InitTemplate("season-leg-placement-form.html")
var rankTemplate = users.SessionTemplate{Template: tar.InitTemplate("base.html", "rank.html")}
var leaderboardTemplate = users.SessionTemplate{Template: tar.InitTemplate("base.html", "season-leaderboard.html")}
var teamTemplate = users.SessionTemplate{Template: tar.InitTemplate("base.html", "team.html")}
var teamsTemplate = users.SessionTemplate{Template: tar.InitTemplate("base.html", "teams.html")}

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
			w.WriteHeader(http.StatusOK)
		})

		r.HandleFunc("/list", func(w http.ResponseWriter, r *http.Request) {
			seasons, err := repo.List(r.Context())
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
				return
			}

			if err := seasonsListTemplate.Execute(w, struct {
				Seasons []Season
			}{
				Seasons: seasons,
			}); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
				return
			}

			w.WriteHeader(http.StatusOK)
		})

		r.HandleFunc("/{season-id}", users.Authorized(&SeasonEndpoint{repo: repo}))

		r.HandleFunc("/{season-id}/play", users.Authorized(&SeasonPlayEndpoint{repo: repo}))

		r.HandleFunc("/{season-id}/view", users.Authorized(&SeasonViewEndpoint{repo: repo}))

		r.HandleFunc("/{season-id}/player/{player-id}", users.Authorized(&SeasonPlayerEndpoint{repo: repo}))

		r.HandleFunc("/team/create", func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
				return
			}

			seasonID, err := uuid.Parse(r.PostFormValue("season-id"))
			if err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
				return
			}

			partnerA := r.PostFormValue("partnerA")
			partnerB := r.PostFormValue("partnerB")

			if _, err := repo.CreateTeam(r.Context(), seasonID, Team{
				PartnerA: partnerA,
				PartnerB: partnerB,
			}); err != nil {
				w.WriteHeader(500)
				w.Write([]byte(err.Error()))
				return
			}

			w.Header().Add("HX-Trigger", "season-update")
			w.WriteHeader(http.StatusOK)
		})

		r.HandleFunc("/{season-id}/team/{team-id}", users.Authorized(&SeasonTeamEndpoint{repo: repo}))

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
				Endpoint: fmt.Sprintf("/seasons/%s/team", seasonID),
				Items:    teams,
			})

			w.WriteHeader(http.StatusOK)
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

			locale := r.PostFormValue("locale")

			if _, err := repo.CreateLeg(r.Context(), season, Leg{
				Locale: locale,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Add("HX-Trigger", "leg-update")
			w.WriteHeader(http.StatusOK)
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
				Endpoint: fmt.Sprintf("/seasons/%s/leg", seasonID),
				Items:    legs,
			})

			w.WriteHeader(http.StatusOK)
		})

		r.HandleFunc("/{season-id}/leg/{leg-id}", users.Authorized(&SeasonLegEndpoint{repo: repo}))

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

				w.WriteHeader(http.StatusOK)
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
				w.WriteHeader(http.StatusOK)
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

			w.WriteHeader(http.StatusOK)
		})

		r.HandleFunc("/leg/rank", users.Authorized(&SeasonLegTeamRanksEndpoint{repo: repo}))

		r.HandleFunc("/leg/{leg-id}/rank/finalize", users.Authorized(&SeasonLegTeamRankingsFinalizeEndpoint{repo: repo}))

		r.HandleFunc("/leg/{leg-id}/rank/{rank-id}", users.Authorized(&SeasonLegTeamRankEndpoint{repo: repo}))

		r.HandleFunc("/leg/reveal", users.Authorized(&SeasonLegRevealEndpoint{repo: repo}))

		r.HandleFunc("/{season-id}/leaderboard", users.Authorized(&SeasonLeaderboardEndpoint{repo: repo}))

		r.HandleFunc("/{season-id}/teams", users.Authorized(&SeasonTeamsEndpoint{repo: repo}))

		r.HandleFunc("/{season-id}/leg/{leg-id}/finalize", users.Authorized(&SeasonLegFinalizeEndpoint{repo: repo}))
	}
}

type SeasonsEndpoint struct {
	users.AuthorizedResource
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
	if err := seasonsTemplate.Execute(w, session, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *SeasonsEndpoint) GetWithAdmin(w http.ResponseWriter, r *http.Request, session users.Session) {
	if err := seasonsAdminTemplate.Execute(w, session, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

type SeasonLegEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonLegEndpoint) Get(w http.ResponseWriter, r *http.Request, session users.Session) {
	seasonID, err := uuid.Parse(chi.URLParam(r, "season-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	legID, err := uuid.Parse(chi.URLParam(r, "leg-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	season, err := e.repo.Get(r.Context(), seasonID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	leg, err := e.repo.GetLeg(r.Context(), legID)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	teams, err := e.repo.ListLegTeamsNotPlaced(r.Context(), leg)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	if err := legTemplate.Execute(w, session, struct {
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

	w.WriteHeader(http.StatusOK)
}

type SeasonEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonEndpoint) Get(w http.ResponseWriter, r *http.Request, session users.Session) {
	seasonID, err := uuid.Parse(chi.URLParam(r, "season-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if ok, err := e.repo.PlayerSeasonInitialized(r.Context(), seasonID, session.Player.ID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else if ok {
		http.Redirect(w, r, fmt.Sprintf("/seasons/%s/leaderboard", seasonID), http.StatusSeeOther)
		return
	}

	season, err := e.repo.Get(r.Context(), seasonID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := seasonInitTemplate.Execute(w, session, struct {
		Season Season
	}{
		Season: season,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

type SeasonPlayEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonPlayEndpoint) Post(w http.ResponseWriter, r *http.Request, session users.Session) {
	seasonID, err := uuid.Parse(chi.URLParam(r, "season-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := e.repo.CreatePlayerSeason(r.Context(), seasonID, session.Player.ID, false); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/seasons/%s/leaderboard", seasonID), http.StatusSeeOther)
}

type SeasonViewEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonViewEndpoint) Post(w http.ResponseWriter, r *http.Request, session users.Session) {
	seasonID, err := uuid.Parse(chi.URLParam(r, "season-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := e.repo.CreatePlayerSeason(r.Context(), seasonID, session.Player.ID, true); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/seasons/%s/leaderboard", seasonID), http.StatusSeeOther)
}

type SeasonLegTeamRanksEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonLegTeamRanksEndpoint) Get(w http.ResponseWriter, r *http.Request, session users.Session) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	legID, err := uuid.Parse(r.FormValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	leg, err := e.repo.GetLeg(r.Context(), legID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	season, err := e.repo.Get(r.Context(), leg.SeasonID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	unrankedTeams, err := e.repo.ListUnrankedLegTeams(r.Context(), leg, session.Player.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rankedTeams, err := e.repo.ListRankedLegTeams(r.Context(), leg, session.Player.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	usedRanks := map[int]struct{}{}
	for _, rankedTeam := range rankedTeams {
		usedRanks[rankedTeam.Rank] = struct{}{}
	}

	total := len(unrankedTeams) + len(rankedTeams)
	ranks := make([]int, 0, total)
	for i := 1; i <= total; i++ {
		if _, ok := usedRanks[i]; ok {
			continue
		}
		ranks = append(ranks, i)
	}

	if err := rankTemplate.Execute(w, session, struct {
		Season        Season
		Leg           Leg
		UnrankedTeams []Team
		RankedTeams   []RankedTeam
		Ranks         []int
	}{
		Season:        season,
		Leg:           leg,
		UnrankedTeams: unrankedTeams,
		RankedTeams:   rankedTeams,
		Ranks:         ranks,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *SeasonLegTeamRanksEndpoint) Post(w http.ResponseWriter, r *http.Request, session users.Session) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	legID, err := uuid.Parse(r.PostFormValue("leg-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	leg, err := e.repo.GetLeg(r.Context(), legID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var playerLegID uuid.UUID
	if playerLeg, err := e.repo.GetPlayerLeg(r.Context(), session.Player.ID, legID); err != nil {
		playerLegID, err = e.repo.CreatePlayerLeg(r.Context(), session.Player.ID, legID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		playerLegID = playerLeg.ID
	}

	teamID, err := uuid.Parse(r.PostFormValue("team-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rank, err := strconv.ParseInt(r.PostFormValue("rank"), 10, 8)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if _, err := e.repo.CreateRanking(r.Context(), playerLegID, teamID, int(rank)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/seasons/leg/rank?id=%s", leg.ID), http.StatusSeeOther)
}

type SeasonLegTeamRankEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonLegTeamRankEndpoint) Delete(w http.ResponseWriter, r *http.Request, session users.Session) {
	legID, err := uuid.Parse(chi.URLParam(r, "leg-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rankID, err := uuid.Parse(chi.URLParam(r, "rank-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := e.repo.DeleteRank(r.Context(), rankID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("HX-Redirect", fmt.Sprintf("/seasons/leg/rank?id=%s", legID))
}

type SeasonLegTeamRankingsFinalizeEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonLegTeamRankingsFinalizeEndpoint) Post(w http.ResponseWriter, r *http.Request, session users.Session) {
	legID, err := uuid.Parse(chi.URLParam(r, "leg-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	leg, err := e.repo.GetLeg(r.Context(), legID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	playerLeg, err := e.repo.GetPlayerLeg(r.Context(), session.Player.ID, legID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	playerLeg.Finalized = true

	if err := e.repo.UpdatePlayerLeg(r.Context(), playerLeg); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("HX-Redirect", fmt.Sprintf("/seasons/%s/player/%s", leg.SeasonID, session.Player.ID))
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

	playerLeg, err := e.repo.GetPlayerLeg(r.Context(), session.Player.ID, legID)
	if err != nil {
		_, err = e.repo.CreatePlayerLeg(r.Context(), session.Player.ID, legID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if playerLeg, err = e.repo.GetPlayerLeg(r.Context(), session.Player.ID, legID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	playerLeg.Revealed = true

	if err := e.repo.UpdatePlayerLeg(r.Context(), playerLeg); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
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

	season, err := e.repo.GetWithPlayerPerspective(r.Context(), seasonID, session.Player.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	nextPlayerLeg, err := e.repo.GetNextPlayerLeg(r.Context(), seasonID, session.Player.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Println(nextPlayerLeg)

	viewOnly, err := e.repo.SeasonViewOnly(r.Context(), seasonID, session.Player.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	seasonPlayers, err := e.repo.GetPlayersWithPlayerPerspective(r.Context(), seasonID, session.Player.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := leaderboardTemplate.Execute(w, session, struct {
		Session       users.Session
		Season        Season
		NextPlayerLeg *Leg
		ViewOnly      bool
		Players       []SeasonPlayer
	}{
		Session:       session,
		Season:        season,
		NextPlayerLeg: nextPlayerLeg,
		ViewOnly:      viewOnly,
		Players:       seasonPlayers,
	}); err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}

	w.WriteHeader(http.StatusOK)
}

type SeasonTeamEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonTeamEndpoint) Get(w http.ResponseWriter, r *http.Request, session users.Session) {
	teamID, err := uuid.Parse(chi.URLParam(r, "team-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := teamTemplate.Execute(w, session, struct {
		TeamID uuid.UUID
	}{
		TeamID: teamID,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

type SeasonTeamsEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonTeamsEndpoint) Get(w http.ResponseWriter, r *http.Request, session users.Session) {
	seasonID, err := uuid.Parse(chi.URLParam(r, "season-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	season, err := e.repo.GetWithPlayerPerspective(r.Context(), seasonID, session.Player.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	viewOnly, err := e.repo.SeasonViewOnly(r.Context(), seasonID, session.Player.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	teamsRankings, err := e.repo.GetSeasonTeamRankings(r.Context(), seasonID, session.Player.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	playerRankings, err := e.repo.GetSeasonTeamRankingsByPlayer(r.Context(), seasonID, session.Player.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := teamsTemplate.Execute(w, session, struct {
		Season   Season
		ViewOnly bool
		Teams    []TeamRankings
		Players  []PlayerTeamRankings
	}{
		Season:   season,
		ViewOnly: viewOnly,
		Teams:    teamsRankings,
		Players:  playerRankings,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

type SeasonLegFinalizeEndpoint struct {
	users.AuthorizedResource
	repo *Repository
}

func (e *SeasonLegFinalizeEndpoint) Post(w http.ResponseWriter, r *http.Request, session users.Session) {
	legID, err := uuid.Parse(chi.URLParam(r, "leg-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := e.repo.FinalizeLeg(r.Context(), legID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("HX-Redirect", r.Referer())
	w.WriteHeader(http.StatusOK)
}
