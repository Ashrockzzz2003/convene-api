package api

import (
	"net/http"
)

type RouteState string

const (
	RouteEnabled      RouteState = "ENABLED"
	RouteMaintainance RouteState = "MAINTAINANCE"
	RouteDisabled     RouteState = "DISABLED"
)

type RouteConfig struct {
	Prefix string            `koanf:"prefix"`
	Routes map[string]string `koanf:"services"`
}

func (c *RouteConfig) SetEnabled(name string) {
	c.Routes[name] = string(RouteEnabled)
}

func (c *RouteConfig) RouteMaintainance(name string) {
	c.Routes[name] = string(RouteMaintainance)
}

func (c *RouteConfig) SetDisabled(name string) {
	c.Routes[name] = string(RouteDisabled)
}

type RouteEntry struct {
	Name     string
	Path     string
	Register func() http.Handler
	Status   RouteState
}
