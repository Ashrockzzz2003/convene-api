package router

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/go-chi/chi/v5"
)

// ServiceRouter describes a service's HTTP router.
type ServiceRouter struct {
	Middlewares  chi.Middlewares
	Routes       []CommonRouter
	HealthChecks HealthCheck
}

// CommonRouter describes one HTTP route in a service router.
type CommonRouter struct {
	Method      string
	Endpoint    string
	Middlewares chi.Middlewares
	Handler     http.HandlerFunc
}

func (s *ServiceRouter) Handler(log *logger.Logger) http.Handler {
	mux := chi.NewRouter()

	mux.Route("/", func(r chi.Router) {
		// Apply service-wide middlewares
		r.Use(s.Middlewares...)

		// Setup health endpoint
		health := &healthService{
			check: s.HealthChecks,
		}
		r.Get(routeHealth, health.healthHandler)

		// Setup remaining routes
		for _, route := range s.Routes {
			r.With(route.Middlewares...).MethodFunc(
				route.Method,
				route.Endpoint,
				route.Handler,
			)
		}
	})

	return mux
}
