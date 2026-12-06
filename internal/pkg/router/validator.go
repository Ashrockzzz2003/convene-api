package router

import (
	"regexp"

	v "github.com/go-ozzo/ozzo-validation/v4"
)

var (
	methodPattern   = regexp.MustCompile(`^\S(?:.*\S)?$`)
	endpointPattern = regexp.MustCompile(`^/`)
)

func ValidateRoute(route CommonRouter) error {
	return v.ValidateStruct(
		&route,
		v.Field(
			&route.Method,
			v.Required.Error("method is required"),
			v.Match(methodPattern).Error("method must not contain surrounding whitespace"),
		),
		v.Field(
			&route.Endpoint,
			v.Required.Error("endpoint is required"),
			v.Match(endpointPattern).Error("endpoint must start with '/'"),
			v.NotIn(routeHealth).Error("endpoint is reserved for health checks"),
		),
		v.Field(&route.Handler, v.Required.Error("handler is required")),
	)
}
