package api

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/status"
	statushttp "github.com/IAmRiteshKoushik/convene-platform/internal/service/status/http"
	"github.com/go-chi/chi/v5"
)

func BootstrapApi(rc *RouteConfig, i *infra.Infra, log *logger.Logger) http.Handler {

	ds := datarepo.NewStore(i, log)

	routes := []RouteEntry{
		{
			Name: "status",
			Path: "/status",
			Register: func() http.Handler {
				svc := status.NewService(ds, log)
				return statushttp.Router(svc, log)
			},
		},
		// {
		// 	Name: "auth",
		// 	Path: "/auth",
		// Register: func() http.Handler {
		// repo := authrepo.NewRepo(i, log)
		// svc := auth.NewService(repo, log)
		// return authhttp.Router(svc, log)
		// },
		// },
	}

	// Construct router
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
		case RouteDisabled:
			// TODO: Do nothing
		}
	}

	return root
}
