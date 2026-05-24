package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func Routes() http.Handler {

	r := chi.NewRouter()

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
		})
	})

	return r
}