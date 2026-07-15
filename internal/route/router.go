package route

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewApi() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)    // TODO: Replace with customer logger
	r.Use(middleware.Recoverer) // TODO: Reaplace with a customer recoverer

	r.Use(middleware.Heartbeat("/ping"))

	// The API is being labelled as "api/v3" due to historical reasons:
	// "api/v1" powered Anokha 2026 (first Go API)
	// "api/v2" powered Pragati 2026
	//
	// With "api/v3", the goal is to build the backend which unifies the experiences
	// and cleanup the mistakes that were made during the previous iterations.
	// This version aims to be a much generic event-management system which at
	// the time is being written for an ACM conference but is expected to expand
	// into all event management setups.
	r.Route("/api/v3", func(api chi.Router) {
		api.Route("/status", statusRouter)
		api.Route("/auth", authRouter)
	})

	return r
}
