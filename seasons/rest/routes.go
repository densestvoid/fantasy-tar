package rest

import (
	"github.com/densestvoid/the-amazing-race-score-tracker/seasons"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	usersrest "github.com/densestvoid/the-amazing-race-score-tracker/users/rest"
	"github.com/go-chi/chi/v5"
)

func NewSeasonMux(repo *seasons.Repository, userRepo *users.Repository, authorizer *usersrest.Authorizer) func(chi.Router) {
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
					r.Get("/teams", legWrapper.WrapLeg(GetSeasonLegRanksEndpoint(repo)))
					r.Post("/finalize", legWrapper.WrapLeg(PostSeasonLegFinalizeEndpoint(repo)))

					r.Post("/reveal", legWrapper.WrapLeg(PostSeasonLegRevealEndpoint(repo)))

					r.Route("/placements", func(r chi.Router) {
						r.Get("/create", legWrapper.WrapLeg(GetLegPlacementCreate(repo)))
						r.Post("/create", legWrapper.WrapLeg(PostLegPlacementCreate(repo)))

						r.Get("/list", legWrapper.WrapLeg(GetLegPlacementList(repo)))
					})

					r.Route("/ranks", func(r chi.Router) {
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
