package rest

import (
	"fmt"
	"net/http"
	"strconv"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/season"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/session"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

var (
	placementFormTemplate = tar.InitTemplate("seasons/leg-placement-form.html")
	legTemplate           = InitSeasonTemplate("seasons/leg.html")
	placeTemplate         = InitSeasonTemplate("seasons/place.html")
	rankTemplate          = InitSeasonTemplate("seasons/rank.html")
	legRanksTemplate      = InitSeasonTemplate("seasons/leg-ranks.html")
)

type LegEndpoints struct {
	seasonRepo season.Repository
}

func (e *LegEndpoints) GetSeasonLegEndpoint(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, r.URL.JoinPath("places").String(), 303)
}

func (e *LegEndpoints) PostLegCreate(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SeasonCtxKey{}).(season.Season)

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	locale := r.PostFormValue("locale")

	if _, err := e.seasonRepo.CreateLeg(r.Context(), s.ID, season.Leg{
		Locale: locale,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("HX-Trigger", "leg-update")
	w.WriteHeader(http.StatusOK)
}

func (e *LegEndpoints) GetLegList(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SeasonCtxKey{}).(season.Season)

	legs, err := e.seasonRepo.ListLegs(r.Context(), s.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tar.ListTemplate.Execute(w, tar.List[season.Leg]{
		Endpoint: fmt.Sprintf("/seasons/%s/legs", s.ID),
		Items:    legs,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (e *LegEndpoints) GetLegPlacementCreate(w http.ResponseWriter, r *http.Request) {
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	l := r.Context().Value(LegCtxKey{}).(season.Leg)

	teams, err := e.seasonRepo.ListLegTeamsNotPlaced(r.Context(), l)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := placementFormTemplate.Execute(w, struct {
		Season season.Season
		Leg    season.Leg
		Teams  []season.Team
	}{
		Season: seas,
		Leg:    l,
		Teams:  teams,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *LegEndpoints) GetLegPlacementList(w http.ResponseWriter, r *http.Request) {
	l := r.Context().Value(LegCtxKey{}).(season.Leg)

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	placements, err := e.seasonRepo.ListPlacements(r.Context(), l)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tar.ListTemplate.Execute(w, tar.List[season.ListedPlacement]{
		Endpoint: "placement",
		Items:    placements,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *LegEndpoints) GetSeasonLegTeamPlacesEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(session.Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	l := r.Context().Value(LegCtxKey{}).(season.Leg)

	unplacedTeams, err := e.seasonRepo.ListUnplacedLegTeams(r.Context(), l)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	placedTeams, err := e.seasonRepo.ListPlacedLegTeams(r.Context(), l)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	usedPlaces := map[int]struct{}{}
	for _, placedTeam := range placedTeams {
		usedPlaces[placedTeam.Place] = struct{}{}
	}

	total := len(unplacedTeams) + len(placedTeams)
	places := make([]int, 0, total)
	for i := 1; i <= total; i++ {
		if _, ok := usedPlaces[i]; ok {
			continue
		}
		places = append(places, i)
	}

	if err := placeTemplate.Execute(w, map[string]interface{}{
		"Session":       s,
		"Season":        seas,
		"Leg":           l,
		"UnplacedTeams": unplacedTeams,
		"PlacedTeams":   placedTeams,
		"Places":        places,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *LegEndpoints) PostSeasonLegTeamPlacesEndpoint(w http.ResponseWriter, r *http.Request) {
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	l := r.Context().Value(LegCtxKey{}).(season.Leg)

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	teamID, err := uuid.Parse(r.PostFormValue("team-id"))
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

	if _, err := e.seasonRepo.CreatePlacement(r.Context(), l.ID, teamID, season.Placement{
		Place:      int(place),
		Winner:     winner,
		Eliminated: eliminated,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/seasons/%s/legs/%s/places", seas.ID, l.ID), http.StatusSeeOther)
}

func (e *LegEndpoints) DeleteSeasonLegTeamPlaceEndpoint(w http.ResponseWriter, r *http.Request) {
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	l := r.Context().Value(LegCtxKey{}).(season.Leg)

	placeID, err := uuid.Parse(chi.URLParam(r, "place-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := e.seasonRepo.DeletePlace(r.Context(), placeID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("HX-Redirect", fmt.Sprintf("/seasons/%s/legs/%s/places", seas.ID, l.ID))
	w.WriteHeader(200)
}

func (e *LegEndpoints) PostSeasonLegTeamPlacesFinalizeEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(session.Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	l := r.Context().Value(LegCtxKey{}).(season.Leg)

	if err := e.seasonRepo.FinalizeLeg(r.Context(), l.ID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("HX-Redirect", fmt.Sprintf("/seasons/%s/players/%s", seas.ID, s.PlayerID))
	w.WriteHeader(http.StatusOK)
}

func (e *LegEndpoints) GetSeasonLegTeamRanksEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(session.Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	l := r.Context().Value(LegCtxKey{}).(season.Leg)

	unrankedTeams, err := e.seasonRepo.ListUnrankedLegTeams(r.Context(), l, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rankedTeams, err := e.seasonRepo.ListRankedLegTeams(r.Context(), l, s.PlayerID)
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

	if err := rankTemplate.Execute(w, map[string]interface{}{
		"Session":       s,
		"Season":        seas,
		"Leg":           l,
		"UnrankedTeams": unrankedTeams,
		"RankedTeams":   rankedTeams,
		"Ranks":         ranks,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (e *LegEndpoints) PostSeasonLegTeamRanksEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(session.Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	l := r.Context().Value(LegCtxKey{}).(season.Leg)

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var playerLegID uuid.UUID
	if playerLeg, err := e.seasonRepo.GetPlayerLeg(r.Context(), s.PlayerID, l.ID); err != nil {
		playerLegID, err = e.seasonRepo.CreatePlayerLeg(r.Context(), s.PlayerID, l.ID)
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

	if _, err := e.seasonRepo.CreateRanking(r.Context(), playerLegID, teamID, int(rank)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/seasons/%s/legs/%s/ranks", seas.ID, l.ID), http.StatusSeeOther)
}

func (e *LegEndpoints) DeleteSeasonLegTeamRankEndpoint(w http.ResponseWriter, r *http.Request) {
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	l := r.Context().Value(LegCtxKey{}).(season.Leg)
	rankID, err := uuid.Parse(chi.URLParam(r, "rank-id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := e.seasonRepo.DeleteRank(r.Context(), rankID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("HX-Redirect", fmt.Sprintf("/seasons/%s/legs/%s/ranks", seas.ID, l.ID))
	w.WriteHeader(200)
}

func (e *LegEndpoints) PostSeasonLegTeamRankingsFinalizeEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(session.Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	l := r.Context().Value(LegCtxKey{}).(season.Leg)

	playerLeg, err := e.seasonRepo.GetPlayerLeg(r.Context(), s.PlayerID, l.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	playerLeg.Finalized = true

	if err := e.seasonRepo.UpdatePlayerLeg(r.Context(), playerLeg); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("HX-Redirect", fmt.Sprintf("/seasons/%s/players/%s", seas.ID, s.PlayerID))
	w.WriteHeader(http.StatusOK)
}

func (e *LegEndpoints) PostSeasonLegRevealEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(session.Session)
	l := r.Context().Value(LegCtxKey{}).(season.Leg)

	playerLeg, err := e.seasonRepo.GetPlayerLeg(r.Context(), s.PlayerID, l.ID)
	if err != nil {
		_, err = e.seasonRepo.CreatePlayerLeg(r.Context(), s.PlayerID, l.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if playerLeg, err = e.seasonRepo.GetPlayerLeg(r.Context(), s.PlayerID, l.ID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	playerLeg.Revealed = true

	if err := e.seasonRepo.UpdatePlayerLeg(r.Context(), playerLeg); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
}

func (e *LegEndpoints) GetSeasonLegRanksEndpoint(w http.ResponseWriter, r *http.Request) {
	s := r.Context().Value(SessionCtxKey{}).(session.Session)
	seas := r.Context().Value(SeasonCtxKey{}).(season.Season)
	l := r.Context().Value(LegCtxKey{}).(season.Leg)

	revealed, err := e.seasonRepo.GetLegFinalized(r.Context(), seas.ID, l.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else if !revealed {
		http.Error(w, "leg results not revealed", http.StatusUnauthorized)
		return
	}

	viewOnly, err := e.seasonRepo.SeasonViewOnly(r.Context(), seas.ID, s.PlayerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := legRanksTemplate.Execute(w, map[string]interface{}{
		"Session":  s,
		"Season":   seas,
		"Leg":      l,
		"ViewOnly": viewOnly,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
