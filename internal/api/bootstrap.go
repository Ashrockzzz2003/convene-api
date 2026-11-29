package api

import (
	"context"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"

	"github.com/IAmRiteshKoushik/convene-platform/internal/datarepo"
	"github.com/IAmRiteshKoushik/convene-platform/internal/infra"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/mcp"
	mw "github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/service/aiaction"
	convenemcp "github.com/IAmRiteshKoushik/convene-platform/mcp"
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

	aiaction.SetRouter(root, rc.Prefix)

	if mcpHandler := newMCPHandler(rc.Prefix, log); mcpHandler != nil {
		root.Handle("/mcp", mcpHandler)
	}

	return mw.SetCORSHeaders(cors)(root)
}

func newMCPHandler(prefix string, log *logger.Logger) http.Handler {
	base := os.Getenv("CONVENE_BASE_URL")
	if base == "" {
		base = "http://127.0.0.1:8080" + prefix
	}
	tools, err := mcp.Load(convenemcp.CatalogYAML)
	if err != nil {
		log.Error(context.Background(), "mcp catalog", logger.Err(err))
		return nil
	}
	handler, err := mcp.NewHTTP(base, os.Getenv("CONVENE_SESSION"), tools)
	if err != nil {
		log.Error(context.Background(), "mcp http", logger.Err(err))
		return nil
	}
	return handler
}
