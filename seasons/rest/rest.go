package rest

import (
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/seasons"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	usersrest "github.com/densestvoid/the-amazing-race-score-tracker/users/rest"
)

type SeasonTemplate struct {
	usersrest.SessionTemplate
}

type seasonData struct {
	Season seasons.Season
	Data   any
}

func (t *SeasonTemplate) Execute(wr io.Writer, session users.Session, season seasons.Season, data any) error {
	return t.SessionTemplate.Execute(wr, session, seasonData{
		Season: season,
		Data:   data,
	})
}

func InitTemplate(filename string) SeasonTemplate {
	return SeasonTemplate{
		SessionTemplate: usersrest.SessionTemplate{
			Template: tar.InitTemplate("base.html", "authed-base.html", "seasons/base.html", "seasons/partials/*.html", filename),
		},
	}
}

var (
	// Seasons templates
	seasonsListTemplate = tar.InitTemplate("seasons/seasons-list.html")

	seasonsTemplate      = usersrest.InitTemplate("seasons/seasons.html")
	seasonsAdminTemplate = usersrest.InitTemplate("seasons/seasons-admin.html")

	// Season templates
	placementFormTemplate = tar.InitTemplate("seasons/leg-placement-form.html")

	seasonInitTemplate  = InitTemplate("seasons/init.html")
	seasonTemplate      = InitTemplate("seasons/player.html")
	seasonViewTemplate  = InitTemplate("seasons/player-view.html")
	seasonAdminTemplate = InitTemplate("seasons/admin.html")
	legTemplate         = InitTemplate("seasons/leg.html")
	rankTemplate        = InitTemplate("seasons/rank.html")
	leaderboardTemplate = InitTemplate("seasons/leaderboard.html")
	teamTemplate        = InitTemplate("seasons/team.html")
	teamsTemplate       = InitTemplate("seasons/teams.html")
)

func NewMux(repo *seasons.Repository, userRepo *users.Repository, authorizer *usersrest.Authorizer) func(chi.Router) {
	return func(r chi.Router) {
		seasoner := NewSeasoner(repo, authorizer)
		legWrapper := NewLegWrapper(repo, seasoner)
		teamWrapper := NewTeamWrapper(repo, seasoner)

		r.Get("/", authorizer.Authorize(GetSeasonsEndpoint(repo)))
		r.Post("/create", authorizer.Authorize(PostSeasonsCreateEndpoint(repo)))
		r.Get("/list", authorizer.Authorize(GetSeasonsListEndpoint(repo)))

		r.Route("/{season-id}", func(r chi.Router) {
			r.Get("/", seasoner.Season(GetSeasonEndpoint(repo)))
			r.Post("/play", seasoner.Season(PostPlayerSeasonPlayEndpoint(repo)))
			r.Post("/view", seasoner.Season(PostPlayerSeasonViewEndpoint(repo)))
			r.Get("/player/{player-id}", seasoner.Season(GetSeasonPlayerEndpoint(repo, userRepo)))
			r.Get("/leaderboard", seasoner.Season(GetSeasonLeaderboardEndpoint(repo)))

			r.Route("/legs", func(r chi.Router) {
				r.Post("/create", seasoner.Season(PostLegCreate(repo)))
				r.Get("/list", seasoner.Season(GetLegList(repo)))

				r.Route("/{leg-id}", func(r chi.Router) {
					r.Get("/", legWrapper.WrapLeg(GetSeasonLegEndpoint(repo)))
					r.Post("/finalize", legWrapper.WrapLeg(PostSeasonLegFinalizeEndpoint(repo)))

					r.Post("/reveal", legWrapper.WrapLeg(PostSeasonLegRevealEndpoint(repo)))

					r.Route("/placement", func(r chi.Router) {
						r.Get("/create", legWrapper.WrapLeg(GetLegPlacementCreate(repo)))
						r.Post("/create", legWrapper.WrapLeg(PostLegPlacementCreate(repo)))

						r.Get("/list", legWrapper.WrapLeg(GetLegPlacementList(repo)))
					})

					r.Route("/rank", func(r chi.Router) {
						r.Get("/", legWrapper.WrapLeg(GetSeasonLegTeamRanksEndpoint(repo)))
						r.Post("/", legWrapper.WrapLeg(PostSeasonLegTeamRanksEndpoint(repo)))
						r.Post("/finalize", legWrapper.WrapLeg(PostSeasonLegTeamRankingsFinalizeEndpoint(repo)))
						r.Delete("/{rank-id}", legWrapper.WrapLeg(DeleteSeasonLegTeamRankEndpoint(repo)))
					})
				})
			})

			r.Route("/teams", func(r chi.Router) {
				r.Get("/", seasoner.Season(GetSeasonTeamsEndpoint(repo)))
				r.Post("/create", seasoner.Season(PostTeamsCreate(repo)))
				r.Get("/list", seasoner.Season(GetTeamsList(repo)))

				r.Get("/{team-id}", teamWrapper.WrapTeam(GetSeasonTeamEndpoint(repo)))
			})
		})
	}
}

func GetSeasonsEndpoint(repo *seasons.Repository) usersrest.Authorized {
	return func(session users.Session) http.HandlerFunc {
		if session.AdminEnabled {
			return GetSeasonsWithAdminEndpoint(repo, session)
		}

		return GetSeasonsWithoutAdminEndpoint(repo, session)
	}
}

func GetSeasonsWithoutAdminEndpoint(repo *seasons.Repository, session users.Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := seasonsTemplate.Execute(w, session, nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func GetSeasonsWithAdminEndpoint(repo *seasons.Repository, session users.Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := seasonsAdminTemplate.Execute(w, session, nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func PostSeasonsCreateEndpoint(repo *seasons.Repository) usersrest.Authorized {
	return func(session users.Session) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			number, err := strconv.ParseInt(r.PostFormValue("season-number"), 10, 8)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			player := seasons.Season{Number: int(number)}
			if _, err := repo.Create(r.Context(), player); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Add("HX-Trigger", "season-update")
			w.WriteHeader(http.StatusOK)
		}
	}
}

func GetSeasonsListEndpoint(repo *seasons.Repository) usersrest.Authorized {
	return func(session users.Session) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			seasonLists, err := repo.List(r.Context())
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := seasonsListTemplate.Execute(w, struct {
				Seasons []seasons.Season
			}{
				Seasons: seasonLists,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func GetSeasonLegEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.Season, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			teams, err := repo.ListLegTeamsNotPlaced(r.Context(), leg)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := legTemplate.Execute(w, session, season, struct {
				Leg   seasons.Leg
				Teams []seasons.Team
			}{
				Leg:   leg,
				Teams: teams,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func GetSeasonEndpoint(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.Season) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if ok, err := repo.PlayerSeasonInitialized(r.Context(), season.ID, session.Player.ID); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			} else if ok {
				http.Redirect(w, r, fmt.Sprintf("/seasons/%s/leaderboard", season.ID), http.StatusSeeOther)
				return
			}

			if err := seasonInitTemplate.Execute(w, session, season, nil); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func PostPlayerSeasonPlayEndpoint(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.Season) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := repo.CreatePlayerSeason(r.Context(), season.ID, session.Player.ID, false); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, fmt.Sprintf("/seasons/%s/leaderboard", season.ID), http.StatusSeeOther)
		}
	}
}

func PostPlayerSeasonViewEndpoint(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.Season) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := repo.CreatePlayerSeason(r.Context(), season.ID, session.Player.ID, true); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, fmt.Sprintf("/seasons/%s/leaderboard", season.ID), http.StatusSeeOther)
		}
	}
}

func GetSeasonLegTeamRanksEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.Season, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			unrankedTeams, err := repo.ListUnrankedLegTeams(r.Context(), leg, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			rankedTeams, err := repo.ListRankedLegTeams(r.Context(), leg, session.Player.ID)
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

			if err := rankTemplate.Execute(w, session, season, struct {
				Leg           seasons.Leg
				UnrankedTeams []seasons.Team
				RankedTeams   []seasons.RankedTeam
				Ranks         []int
			}{
				Leg:           leg,
				UnrankedTeams: unrankedTeams,
				RankedTeams:   rankedTeams,
				Ranks:         ranks,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func PostSeasonLegTeamRanksEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.Season, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			var playerLegID uuid.UUID
			if playerLeg, err := repo.GetPlayerLeg(r.Context(), session.Player.ID, leg.ID); err != nil {
				playerLegID, err = repo.CreatePlayerLeg(r.Context(), session.Player.ID, leg.ID)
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

			if _, err := repo.CreateRanking(r.Context(), playerLegID, teamID, int(rank)); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, fmt.Sprintf("/seasons/%s/legs/%s/rank", season.ID, leg.ID), http.StatusSeeOther)
		}
	}
}

func DeleteSeasonLegTeamRankEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.Season, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			rankID, err := uuid.Parse(chi.URLParam(r, "rank-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := repo.DeleteRank(r.Context(), rankID); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Add("HX-Redirect", fmt.Sprintf("/seasons/%s/legs/%s/rank", season.ID, leg.ID))
		}
	}
}

func PostSeasonLegTeamRankingsFinalizeEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.Season, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			playerLeg, err := repo.GetPlayerLeg(r.Context(), session.Player.ID, leg.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			playerLeg.Finalized = true

			if err := repo.UpdatePlayerLeg(r.Context(), playerLeg); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Add("HX-Redirect", fmt.Sprintf("/seasons/%s/player/%s", season.ID, session.Player.ID))
			w.WriteHeader(http.StatusOK)
		}
	}
}

func PostSeasonLegRevealEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.Season, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			playerLeg, err := repo.GetPlayerLeg(r.Context(), session.Player.ID, leg.ID)
			if err != nil {
				_, err = repo.CreatePlayerLeg(r.Context(), session.Player.ID, leg.ID)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				if playerLeg, err = repo.GetPlayerLeg(r.Context(), session.Player.ID, leg.ID); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
			}

			playerLeg.Revealed = true

			if err := repo.UpdatePlayerLeg(r.Context(), playerLeg); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
		}
	}
}

func GetSeasonLeaderboardEndpoint(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.Season) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			nextPlayerLeg, err := repo.GetNextPlayerLeg(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			viewOnly, err := repo.SeasonViewOnly(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			seasonPlayers, err := repo.GetPlayersWithPlayerPerspective(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := leaderboardTemplate.Execute(w, session, season, struct {
				NextPlayerLeg *seasons.Leg
				ViewOnly      bool
				Players       []seasons.SeasonPlayer
			}{
				NextPlayerLeg: nextPlayerLeg,
				ViewOnly:      viewOnly,
				Players:       seasonPlayers,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func GetSeasonTeamEndpoint(repo *seasons.Repository) WrappedTeam {
	return func(session users.Session, season seasons.Season, team seasons.Team) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := teamTemplate.Execute(w, session, season, struct {
				Team seasons.Team
			}{
				Team: team,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func GetSeasonTeamsEndpoint(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.Season) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			viewOnly, err := repo.SeasonViewOnly(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			teamsRankings, err := repo.GetSeasonTeamRankings(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			playerRankings, err := repo.GetSeasonTeamRankingsByPlayer(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := teamsTemplate.Execute(w, session, season, struct {
				ViewOnly bool
				Teams    []seasons.TeamRankings
				Players  []seasons.PlayerTeamRankings
			}{
				ViewOnly: viewOnly,
				Teams:    teamsRankings,
				Players:  playerRankings,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func PostSeasonLegFinalizeEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.Season, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := repo.FinalizeLeg(r.Context(), leg.ID); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Add("HX-Redirect", r.Referer())
			w.WriteHeader(http.StatusOK)
		}
	}
}
