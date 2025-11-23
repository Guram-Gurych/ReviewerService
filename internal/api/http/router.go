package http

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"net/http"
)

func (h *Handler) InitRoutes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))

	r.Get("/stats", h.getStats)

	r.Route("/team", func(r chi.Router) {
		r.Post("/add", h.createTeam)
		r.Get("/get", h.getTeam)
	})

	r.Route("/users", func(r chi.Router) {
		r.Post("/setIsActive", h.setUserActive)
		r.Get("/getReview", h.getUserPRs)
	})

	r.Route("/pullRequest", func(r chi.Router) {
		r.Post("/create", h.createPR)
		r.Post("/merge", h.mergePR)
		r.Post("/reassign", h.reassignReviewer)
	})

	return r
}
