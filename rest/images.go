package rest

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/data/season"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/image"
)

var (
	getImageTemplate    = tar.InitTemplate("seasons/components/image/get-image.html")
	putImageTemplate    = tar.InitTemplate("seasons/components/image/put-image.html")
	deleteImageTemplate = tar.InitTemplate("seasons/components/image/delete-image.html")
)

type TeamImageEndpoints struct {
	seasonRepo    *season.Repository
	imageProvider *image.S3Provider
}

func NewTeamImageEndpoints(imageProvider *image.S3Provider, seasonRepo *season.Repository) *TeamImageEndpoints {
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
}

func (e *TeamImageEndpoints) GetImageGetComponent(w http.ResponseWriter, r *http.Request) {
	team := r.Context().Value(TeamCtxKey{}).(season.Team)

	imageReq, err := e.imageProvider.ReadURL(r.Context(), team.ID)
	if err != nil {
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
}
