package api

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/go-chi/chi/v5"
)

func BootstrapApi(rc *RouteConfig, i *infra.Infra, log *logger.Logger) http.Handler {
	ds := datarepo.NewStore(i, log)
	routes := createRouteTree(ds, log)
	root := chi.NewRouter()

	for _, route := range routes {
		state, ok := rc.Routes[route.Name]
		if !ok {
			continue
		}

		switch RouteState(state) {
		case RouteEnabled:
			root.Mount(rc.Prefix+route.Path, route.Register())
		case RouteMaintainance:
			// TODO: Setup maintainance middleware
		default:
		}
	}

	return root
}
