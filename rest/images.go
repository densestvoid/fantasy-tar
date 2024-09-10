package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	imageData "github.com/densestvoid/the-amazing-race-score-tracker/data/image"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/season"
	imageService "github.com/densestvoid/the-amazing-race-score-tracker/services/image"
)

var (
	getImageTemplate    = tar.InitTemplate("seasons/components/image/get-image.html")
	putImageTemplate    = tar.InitTemplate("seasons/components/image/put-image.html")
	deleteImageTemplate = tar.InitTemplate("seasons/components/image/delete-image.html")
)

type ImageEndpoints struct {
	seasonRepo season.Repository
	imageRepo  imageData.Repository
	imageStore imageService.Store
}

func NewImageEndpoints(seasonRepo season.Repository, imageRepo imageData.Repository, imageStore imageService.Store) *ImageEndpoints {
	return &ImageEndpoints{
		seasonRepo: seasonRepo,
		imageRepo:  imageRepo,
		imageStore: imageStore,
	}
}

func (e *ImageEndpoints) NewMux() func(chi.Router) {
	return func(r chi.Router) {
		r.Use(NewTeamMiddleware(e.seasonRepo))

		r.Put("/", e.Put)
		r.Get("/", e.Get)
		r.Delete("/", e.Delete)
	}
}

func (e *ImageEndpoints) Put(w http.ResponseWriter, r *http.Request) {
	team := r.Context().Value(TeamCtxKey{}).(season.Team)

	img, err := jpeg.Decode(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	imageLocation, err := e.imageStore.Write(r.Context(), img)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := e.imageRepo.Store(r.Context(), team.ID, imageLocation); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *ImageEndpoints) WriteURL(ctx context.Context, teamID fmt.Stringer) (*http.Request, error) {
	return http.NewRequest(http.MethodPut, fmt.Sprintf("/image/%s", teamID), nil)
}

func (e *ImageEndpoints) Get(w http.ResponseWriter, r *http.Request) {
	team := r.Context().Value(TeamCtxKey{}).(season.Team)

	imageLocation, err := e.imageRepo.Get(r.Context(), team.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	img, err := e.imageStore.Read(r.Context(), imageLocation)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	if err := jpeg.Encode(w, img, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *ImageEndpoints) ReadURL(ctx context.Context, teamID fmt.Stringer) (*http.Request, error) {
	idUUID, err := uuid.Parse(teamID.String())
	if err != nil {
		return nil, err
	}

	if _, err := e.imageRepo.Get(ctx, idUUID); err != nil {
		return nil, imageData.ErrDoesNotExist
	}

	return http.NewRequest(http.MethodGet, fmt.Sprintf("/image/%s", teamID), nil)
}

func (e *ImageEndpoints) Delete(w http.ResponseWriter, r *http.Request) {
	team := r.Context().Value(TeamCtxKey{}).(season.Team)

	imageLocation, err := e.imageRepo.Get(r.Context(), team.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	if err := e.imageStore.Delete(r.Context(), imageLocation); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	if err := e.imageRepo.Delete(r.Context(), team.ID); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *ImageEndpoints) DeleteURL(ctx context.Context, teamID fmt.Stringer) (*http.Request, error) {
	return http.NewRequest(http.MethodDelete, fmt.Sprintf("/image/%s", teamID), nil)
}

type TeamImageEndpoints struct {
	seasonRepo    *season.Repository
	imageProvider ImageURLProvider
}

type ImageURLProvider interface {
	WriteURL(ctx context.Context, teamID fmt.Stringer) (*http.Request, error)
	ReadURL(ctx context.Context, teamID fmt.Stringer) (*http.Request, error)
	DeleteURL(ctx context.Context, teamID fmt.Stringer) (*http.Request, error)
}

func NewTeamImageEndpoints(imageProvider ImageURLProvider, seasonRepo *season.Repository) *TeamImageEndpoints {
	return &TeamImageEndpoints{imageProvider: imageProvider, seasonRepo: seasonRepo}
}

func (e *TeamImageEndpoints) NewMux() func(chi.Router) {
	return func(r chi.Router) {
		r.Route("/{team-id}/component", func(r chi.Router) {
			r.Use(NewTeamMiddleware(*e.seasonRepo))

			r.Get("/put", e.GetImagePutComponent)
			r.Get("/get", e.GetImageGetComponent)
			r.Get("/delete", e.GetImageDeleteComponent)
		})

		// Form selections
		r.Post("/component/get", e.GetImageGetComponent)
	}
}

func (e *TeamImageEndpoints) GetImagePutComponent(w http.ResponseWriter, r *http.Request) {
	team := r.Context().Value(TeamCtxKey{}).(season.Team)

	imageReq, err := e.imageProvider.WriteURL(r.Context(), team.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := putImageTemplate.Execute(w, map[string]any{
		"Headers": imageReq.Header,
		"URL":     imageReq.URL.String(),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *TeamImageEndpoints) GetImageGetComponent(w http.ResponseWriter, r *http.Request) {
	teamInterface := r.Context().Value(TeamCtxKey{})
	if teamInterface == nil {
		teamID, err := uuid.Parse(r.FormValue("team-id"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		teamInterface, err = e.seasonRepo.GetTeam(r.Context(), teamID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	team := teamInterface.(season.Team)

	imageReq, err := e.imageProvider.ReadURL(r.Context(), team.ID)
	if errors.Is(err, imageData.ErrDoesNotExist) {
		// Image doesn't exist, nothing to do
		w.WriteHeader(http.StatusOK)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	headersJSON, err := json.Marshal(imageReq.Header)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := getImageTemplate.Execute(w, map[string]any{
		"Headers": string(headersJSON),
		"URL":     imageReq.URL.String(),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *TeamImageEndpoints) GetImageDeleteComponent(w http.ResponseWriter, r *http.Request) {
	team := r.Context().Value(TeamCtxKey{}).(season.Team)

	imageReq, err := e.imageProvider.DeleteURL(r.Context(), team.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	headersJSON, err := json.Marshal(imageReq.Header)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := deleteImageTemplate.Execute(w, map[string]any{
		"Headers": string(headersJSON),
		"URL":     imageReq.URL.String(),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
