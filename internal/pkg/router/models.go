package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// ServiceRouter describes a service's HTTP router.
type ServiceRouter struct {
	AppID        string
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
