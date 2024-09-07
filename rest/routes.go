package rest

import (
	"github.com/densestvoid/the-amazing-race-score-tracker/data/player"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/season"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/session"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/user"
	"github.com/go-chi/chi/v5"
)

func NewSeasonMux(sessionManager *session.Manager, seasonRepo *season.Repository, userManager *user.Manager, playerRepo player.Repository) func(chi.Router) {
	return func(r chi.Router) {
		r.Use(NewSessionMiddleware(sessionManager, userManager))

		seasonEndpoints := NewSeasonEndpoints(*seasonRepo, userManager, playerRepo)
		legEndpoints := LegEndpoints{seasonRepo: *seasonRepo}
		teamEndpoints := TeamEndpoints{seasonRepo: *seasonRepo, playerRepo: playerRepo}

		r.Get("/", seasonEndpoints.GetSeasonsEndpoint)

		r.Get("/create/form", seasonEndpoints.GetSeasonCreateFormEndpoint)
		r.Post("/create", seasonEndpoints.PostSeasonsCreateEndpoint)

		r.Get("/list", seasonEndpoints.GetSeasonsListEndpoint)

		r.Route("/{season-id}", func(r chi.Router) {
			r.Use(NewSeasonMiddleware(*seasonRepo))

			r.Get("/", seasonEndpoints.GetSeasonEndpoint)
			r.Post("/play", seasonEndpoints.PostPlayerSeasonPlayEndpoint)
			r.Post("/view", seasonEndpoints.PostPlayerSeasonViewEndpoint)

			r.Route("/admin", func(r chi.Router) {
				r.Get("/", seasonEndpoints.GetSeasonAdminEndpoint)
				r.Get("/leg", legEndpoints.GetSeasonEditLegEndpoint)
				r.With(NewLegMiddleware(*seasonRepo)).Get("/leg/{leg-id}", legEndpoints.GetSeasonEditLegEndpoint)
				r.Get("/team", teamEndpoints.GetSeasonEditTeamEndpoint)
				r.With(NewTeamMiddleware(*seasonRepo)).Get("/team/{team-id}", teamEndpoints.GetSeasonEditTeamEndpoint)

				r.Route("/components", func(r chi.Router) {
					r.Get("/legs", seasonEndpoints.GetSeasonAdminLegComponentEndpoint)
					r.Get("/teams", seasonEndpoints.GetSeasonAdminTeamComponentEndpoint)
				})
			})

			r.Route("/players/{player-id}", func(r chi.Router) {
				r.Use(NewPlayerMiddleware(playerRepo))

				r.Get("/", seasonEndpoints.GetSeasonPlayerEndpoint)
				r.Route("/components", func(r chi.Router) {
					r.Get("/scoring", seasonEndpoints.GetSeasonPlacementsComponentEndpoint)
					r.Get("/results", seasonEndpoints.GetSeasonResultsComponentEndpoint)
				})
			})

			r.Route("/legs", func(r chi.Router) {
				r.Put("/", legEndpoints.PutLeg)

				r.Route("/{leg-id}", func(r chi.Router) {
					r.Use(NewLegMiddleware(*seasonRepo))

					r.Get("/", legEndpoints.GetSeasonLegEndpoint)
					r.Get("/teams", legEndpoints.GetSeasonLegRanksEndpoint)

					r.Post("/reveal", legEndpoints.PostSeasonLegRevealEndpoint)

					r.Route("/places", func(r chi.Router) {
						r.Get("/", legEndpoints.GetSeasonLegTeamPlacesEndpoint)
						r.Post("/", legEndpoints.PostSeasonLegTeamPlacesEndpoint)

						r.Post("/finalize", legEndpoints.PostSeasonLegTeamPlacesFinalizeEndpoint)
						r.Delete("/{place-id}", legEndpoints.DeleteSeasonLegTeamPlaceEndpoint)
					})

					r.Route("/ranks", func(r chi.Router) {
						r.Get("/", legEndpoints.GetSeasonLegTeamRanksEndpoint)
						r.Post("/", legEndpoints.PostSeasonLegTeamRanksEndpoint)

						r.Post("/finalize", legEndpoints.PostSeasonLegTeamRankingsFinalizeEndpoint)
						r.Delete("/{rank-id}", legEndpoints.DeleteSeasonLegTeamRankEndpoint)
					})

					r.Route("/components", func(r chi.Router) {
						r.Get("/leg-team-rankings-by-player", seasonEndpoints.GetSeasonLegTeamRankingsByPlayerComponentsEndpoint)
					})
				})
			})

			r.Route("/teams", func(r chi.Router) {
				r.Get("/", teamEndpoints.GetSeasonTeamsEndpoint)
				r.Put("/", teamEndpoints.PutTeam)

				r.With(NewTeamMiddleware(*seasonRepo)).Get("/{team-id}", teamEndpoints.GetSeasonTeamEndpoint)

				r.Route("/components", func(r chi.Router) {
					r.Get("/ranks-by-leg", teamEndpoints.GetSeasonTeamRankingsByLegComponentsEndpoint)
					r.Get("/ranks-by-player", teamEndpoints.GetSeasonTeamRankingsByPlayerComponentsEndpoint)
				})
			})

			r.Route("/components", func(r chi.Router) {
				r.Get("/leaderboard", seasonEndpoints.GetSeasonLeaderboardComponentEndpoint)
				r.Get("/leg-rankings", seasonEndpoints.GetSeasonLegRankingsComponentEndpoint)
				r.Get("/team-rankings", seasonEndpoints.GetSeasonTeamRankingsComponentEndpoint)
			})
		})
	}
}
