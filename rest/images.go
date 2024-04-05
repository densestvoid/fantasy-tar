package rest

import (
	"image"
	"image/jpeg"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/densestvoid/the-amazing-race-score-tracker/data/images"
)

func NewImagesMux(repo *images.Repository) func(chi.Router) {
	return func(r chi.Router) {
		r.Get("/{team-id}", func(w http.ResponseWriter, r *http.Request) {
			teamID, err := uuid.Parse(chi.URLParam(r, "team-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			img, err := repo.Get(r.Context(), teamID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Add("Cache-Control", "max-age=360")
			if err := jpeg.Encode(w, img, nil); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		})

		r.Post("/{team-id}", func(w http.ResponseWriter, r *http.Request) {
			teamID, err := uuid.Parse(chi.URLParam(r, "team-id"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			file, _, err := r.FormFile("image")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			img, _, err := image.Decode(file)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			if _, err := repo.Create(r.Context(), teamID, img); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusOK)
		})
	}
}
