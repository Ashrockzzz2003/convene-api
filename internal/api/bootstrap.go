package api

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	mw "github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func BootstrapApi(rc *RouteConfig, cors mw.CORSConfig, i *infra.Infra, log *logger.Logger) http.Handler {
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
		default:
		}
	}

	return mw.SetCORSHeaders(cors)(root)
}
