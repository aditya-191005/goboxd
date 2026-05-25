package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func Routes(ctx *AppContext) http.Handler {

	r := chi.NewRouter()

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
		})
	})

	r.Post("/run", RunHandler(ctx))
	r.Get("/jobs/{id}", JobHandler(ctx))
	r.Get("/metrics", MetricsHandler(ctx))
	return r
}