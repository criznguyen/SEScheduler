package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(h *Handlers, apiKey string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer)
	r.Group(func(r chi.Router) {
		r.Use(RequireAPIKey(apiKey))
		r.Route("/api/v1", func(r chi.Router) {
			r.Post("/jobs", h.CreateJob)
			r.Get("/jobs", h.ListJobs)
			r.Get("/jobs/{id}", h.GetJob)
			r.Put("/jobs/{id}", h.UpdateJob)
			r.Delete("/jobs/{id}", h.DeleteJob)
			r.Get("/runs", h.ListRuns)
			r.Get("/runs/{id}", h.GetRun)
			r.Post("/events/publish", h.PublishEvent)
		})
	})
	r.Get("/health", h.Health)
	r.Get("/ready", h.Ready)
	return r
}
