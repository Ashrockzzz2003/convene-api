package main

import (
	"context"
	"net/http"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/IAmRiteshKoushik/convene-platform/internal/route"
)

type Options struct {
	Config *HTTPServerConfig
	Logger *logger.Logger
}

// The Server is the actual implementation which is abstracted away from
// the external world. It needs to fulfill the Server interface
type Server struct {
	ops    *Options
	server *http.Server
}

// Wires the routes, applies middlewarea and returns a Server ready to Start().
// It does not bind the listening socket; that happes inside Start()
func NewServer(ops *Options) *Server {
	return &Server{
		ops:    ops,
		server: buildHttpServer(ops),
	}
}

func buildHttpServer(ops *Options) *http.Server {
	cfg := ops.Config

	return &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           route.NewRouter(),
		ReadHeaderTimeout: time.Duration(cfg.ReadHeaderTimeoutSeconds) * time.Second,
		ReadTimeout:       time.Duration(cfg.ReadTimeoutSeconds) * time.Second,
		WriteTimeout:      time.Duration(cfg.WriteTimeoutSeconds) * time.Second,
		IdleTimeout:       time.Duration(cfg.IdleTimeoutSeconds) * time.Second,
	}
}

func (i *Server) Start() error                   { return i.server.ListenAndServe() }
func (i *Server) Stop(ctx context.Context) error { return i.server.Shutdown(ctx) }
func (i *Server) Close() error                   { return nil }
