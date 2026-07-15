package httpserver

import (
	"context"
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/config"
	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
)

type Options struct {
	// Server
	AppConfig *config.AppConfig
	Logger    *logger.Logger
}

// The httpServer is the actual implementation which is abstracted away from
// the external world. It needs to fulfill the Server interface
type httpServer struct {
	ops    *Options
	server *http.Server
}

// Wires the routes, applies middlewarea and returns a Server ready to Start().
// It does not bind the listening socket; that happes inside Start()
func NewServer(ops *Options) Server {
	return &httpServer{
		ops:    ops,
		server: buildHttpServer(ops),
	}
}

func buildHttpServer(ops *Options) *http.Server {
	cfg := ops.AppConfig
	httpCfg := cfg.HTTPServer
	prefix := "/" + cfg.AppID

}

func (i *httpServer) Start() error                   { return i.server.ListenAndServe() }
func (i *httpServer) Stop(ctx context.Context) error { return i.server.Shutdown(ctx) }
func (i *httpServer) Close() error                   { return nil }
