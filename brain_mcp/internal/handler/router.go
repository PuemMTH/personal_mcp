package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(memory *MemoryHandler) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/v1/memories", func(r chi.Router) {
		r.Post("/", memory.Store)
		r.Get("/", memory.List)
		r.Post("/search", memory.Search)
		r.Get("/{id}", memory.Get)
		r.Delete("/{id}", memory.Delete)
	})

	return r
}
