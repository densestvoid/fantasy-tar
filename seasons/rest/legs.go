package rest

import (
	"fmt"
	"net/http"
	"strconv"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/seasons"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

var (
	placementFormTemplate = tar.InitTemplate("seasons/leg-placement-form.html")
	legTemplate           = InitTemplate("seasons/leg.html")
	rankTemplate          = InitTemplate("seasons/rank.html")
	legRanksTemplate      = InitTemplate("seasons/leg-ranks.html")
)

type LegWrapper struct {
	repo     *seasons.Repository
	seasoner *Seasoner
}

func NewLegWrapper(repo *seasons.Repository, seasoner *Seasoner) *LegWrapper {
	return &LegWrapper{
		repo:     repo,
		seasoner: seasoner,
	}
}

type WrappedLeg func(session users.Session, season seasons.PerspectiveSeason, leg seasons.Leg) http.HandlerFunc

func (s *LegWrapper) WrapLeg(f WrappedLeg) http.HandlerFunc {
	return s.seasoner.Season(func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			legID, err := uuid.Parse(chi.URLParam(r, "leg-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			leg, err := s.repo.GetLeg(r.Context(), legID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			f(session, season, leg)(w, r)
		}
	})
}

func GetSeasonLegEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.PerspectiveSeason, leg seasons.Leg) http.HandlerFunc {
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

func PostLegCreate(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			locale := r.PostFormValue("locale")

			if _, err := repo.CreateLeg(r.Context(), season.ID, seasons.Leg{
				Locale: locale,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Add("HX-Trigger", "leg-update")
			w.WriteHeader(http.StatusOK)
		}
	}
}

func GetLegList(repo *seasons.Repository) Seasoned {
	return func(session users.Session, season seasons.PerspectiveSeason) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			legs, err := repo.ListLegs(r.Context(), season.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := tar.ListTemplate.Execute(w, tar.List[seasons.Leg]{
				Endpoint: fmt.Sprintf("/seasons/%s/legs", season.ID),
				Items:    legs,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}
	}
}

func GetLegPlacementCreate(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.PerspectiveSeason, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			teams, err := repo.ListLegTeamsNotPlaced(r.Context(), leg)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := placementFormTemplate.Execute(w, struct {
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

func PostLegPlacementCreate(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.PerspectiveSeason, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			teamID, err := uuid.Parse(r.PostFormValue("team-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			team, err := repo.GetTeam(r.Context(), teamID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			place, err := strconv.ParseInt(r.PostFormValue("place"), 10, 8)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			winner := r.PostFormValue("winner") == "on"
			eliminated := r.PostFormValue("eliminated") == "on"

			if _, err := repo.CreatePlacement(r.Context(), leg, team, seasons.Placement{
				Place:      int(place),
				Winner:     winner,
				Eliminated: eliminated,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Add("HX-Trigger", "leg-update")
			w.WriteHeader(http.StatusOK)
		}
	}
}

func GetLegPlacementList(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.PerspectiveSeason, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			placements, err := repo.ListPlacements(r.Context(), leg)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := tar.ListTemplate.Execute(w, tar.List[seasons.ListedPlacement]{
				Endpoint: "placement",
				Items:    placements,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}
func GetSeasonLegTeamRanksEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.PerspectiveSeason, leg seasons.Leg) http.HandlerFunc {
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
	return func(session users.Session, season seasons.PerspectiveSeason, leg seasons.Leg) http.HandlerFunc {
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

			http.Redirect(w, r, fmt.Sprintf("/seasons/%s/legs/%s/ranks", season.ID, leg.ID), http.StatusSeeOther)
		}
	}
}

func DeleteSeasonLegTeamRankEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.PerspectiveSeason, leg seasons.Leg) http.HandlerFunc {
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

			w.Header().Add("HX-Redirect", fmt.Sprintf("/seasons/%s/legs/%s/ranks", season.ID, leg.ID))
		}
	}
}

func PostSeasonLegTeamRankingsFinalizeEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.PerspectiveSeason, leg seasons.Leg) http.HandlerFunc {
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
	return func(session users.Session, season seasons.PerspectiveSeason, leg seasons.Leg) http.HandlerFunc {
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

func PostSeasonLegFinalizeEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.PerspectiveSeason, leg seasons.Leg) http.HandlerFunc {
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

func GetSeasonLegRanksEndpoint(repo *seasons.Repository) WrappedLeg {
	return func(session users.Session, season seasons.PerspectiveSeason, leg seasons.Leg) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			revealed, err := repo.GetLegFinalized(r.Context(), season.ID, leg.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			} else if !revealed {
				http.Error(w, "leg results not revealed", http.StatusUnauthorized)
				return
			}

			viewOnly, err := repo.SeasonViewOnly(r.Context(), season.ID, session.Player.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			teams, err := repo.GetTeamsForLeg(r.Context(), season.ID, leg.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			playerRankings, err := repo.GetTeamRankingsByLegPerPLayer(r.Context(), season.ID, leg.ID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if err := legRanksTemplate.Execute(w, session, season, struct {
				Leg            seasons.Leg
				ViewOnly       bool
				Teams          []seasons.Team
				PlayerRankings []seasons.PlayerLegRanks
			}{
				Leg:            leg,
				ViewOnly:       viewOnly,
				Teams:          teams,
				PlayerRankings: playerRankings,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}
